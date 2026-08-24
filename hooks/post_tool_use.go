package hooks

import (
	"claude-go/api/ollama"
	"claude-go/tools"
	"fmt"
)

// LargeOutputHook：大输出提醒。
//
// 接收参数：
//
//	tc     ToolResult
//	output string
func LargeOutputHook(args ...any) HookResult {
	tc, _ := args[0].(tools.ToolResult)
	output, _ := args[1].(string)
	if len(output) > 100000 {
		fmt.Printf("[HOOK] ⚠ Large output from %s\n", tc.Function.Name)
	}
	return HookResult{}
}

// SummaryHook：大输出提醒。
//
// 接收参数：
//
//	messages *[]ollama.Message
func SummaryHook(args ...any) HookResult {
	tool_cnt := 0
	messages := args[0].(*[]ollama.Message)
	for _, message := range *messages {
		tool_cnt += len(message.ToolResults)
	}
	fmt.Printf("\033[90m[HOOK] Stop: session used %d tool calls\033[0m\n", tool_cnt)
	return HookResult{} // return None = allow stop, return string = force continuation
}
