package hooks

import (
	"claude-go/api/ollama"
	"claude-go/tools"
	"fmt"
	"os"
)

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

// ContextInjectHook 在用户输入提交后、进入 LLM 前触发。CC 中可以拦截或修改输入，教学版只做日志演示。
//
// 接收一个参数：
//
//	query string: 用户输入
func ContextInjectHook(args ...any) HookResult {
	dir := tools.WorkDir
	if dir == "" {
		dir, _ = os.Getwd() // 兜底：WorkDir 未设置时用进程 cwd
	}
	fmt.Printf("\033[90m[HOOK] UserPromptSubmit: working in %s\033[0m\n", dir)
	return HookResult{} // 零值 = 不修改，让 prompt 通过
}

// PermissionHook PreToolUse：权限检查。
// 接收参数：toolName string, args map[string]any
//   - bash：命中黑名单直接拦截
//   - write_file/edit_file：路径逃出 WorkDir 时弹窗询问用户
func PermissionHook(args ...any) HookResult {
	toolName, _ := args[0].(string)
	argv, _ := args[1].(map[string]any)

	switch toolName {
	case "bash":
		cmd, _ := argv["command"].(string)
		if tools.CheckDenyList(cmd) != "" {
			return HookResult{Blocked: true, Message: "Permission denied by deny list"}
		}
	case "write_file", "edit_file":
		path, _ := argv["path"].(string)
		if _, err := tools.SafePath(path); err != nil {
			if !tools.AskUser(toolName, argv, "Writing outside workspace") {
				return HookResult{Blocked: true, Message: "Permission denied by user"}
			}
		}
	}
	return HookResult{}
}

// LogHook PreToolUse：打印工具调用日志。
//
// 接收参数：
//
//	tc ToolCall
func LogHook(args ...any) HookResult {
	tc, _ := args[0].(tools.ToolCall)
	fmt.Printf("[HOOK] %s\n", tc.Function.Name)
	return HookResult{}
}

// LargeOutputHook PostToolUse：大输出提醒。
//
// 接收参数：
//
//	tc     ToolCall,
//	output string
func LargeOutputHook(args ...any) HookResult {
	tc, _ := args[0].(tools.ToolCall)
	output, _ := args[1].(string)
	if len(output) > 100000 {
		fmt.Printf("[HOOK] ⚠ Large output from %s\n", tc.Function.Name)
	}
	return HookResult{}
}

func SummaryHook(args ...any) HookResult {
	tool_cnt := 0
	messages := args[0].(*[]ollama.Message)
	for _, message := range *messages {
		tool_cnt += len(message.ToolCalls)
	}
	fmt.Printf("\033[90m[HOOK] Stop: session used %d tool calls\033[0m\n", tool_cnt)
	return HookResult{} // return None = allow stop, return string = force continuation
}
