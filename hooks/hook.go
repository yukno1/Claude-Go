package hooks

// HookPoint 定义钩子触发点（对应 Claude Code 的 hook 事件名）
type HookPoint string

const (
	HookUserPromptSubmit HookPoint = "UserPromptSubmit" // 用户提交提示词后、发给模型前
	HookPreToolUse       HookPoint = "PreToolUse"       // 工具执行前（可拦截）
	HookPostToolUse      HookPoint = "PostToolUse"      // 工具执行后（观察结果）
	HookStop             HookPoint = "Stop"             // 模型结束本轮回复后
)

// HookContext 是传给每个钩子的上下文，按触发点填充相应字段
type HookContext struct {
	Prompt     string         // UserPromptSubmit：用户输入
	ToolName   string         // Pre/PostToolUse：工具名
	ToolArgs   map[string]any // Pre/PostToolUse：工具参数
	ToolOutput string         // PostToolUse：工具输出
	Response   string         // Stop：模型最终回复
}

// HookResult 是钩子返回值，语义因触发点而异
type HookResult struct {
	Blocked   bool   // PreToolUse：拦截工具执行
	Message   string // 拦截/提示消息
	NewPrompt string // UserPromptSubmit：替换后的提示词（空 = 不修改）
}

// Hook 钩子函数签名
type Hook func(...any) HookResult

// hooks 等价于 Python 的 HOOKS 注册表（保持私有，只通过 RegisterHook 修改）
var hooks = map[HookPoint][]Hook{
	HookUserPromptSubmit: {},
	HookPreToolUse:       {},
	HookPostToolUse:      {},
	HookStop:             {},
}

// RegisterHook 向指定触发点追加一个钩子
func RegisterHook(point HookPoint, h Hook) {
	hooks[point] = append(hooks[point], h)
}

// TriggerHooks 按注册顺序执行某触发点的所有钩子，返回各自的 HookResult
func TriggerHooks(point HookPoint, args ...any) HookResult {
	for _, h := range hooks[point] {
		result := h(args...)
		if (result != HookResult{}) {
			return result
		}
	}
	return HookResult{}
}
