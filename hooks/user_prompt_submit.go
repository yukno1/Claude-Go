package hooks

import (
	"claude-go/agent/harness/tools"
	"fmt"
	"os"
)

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
