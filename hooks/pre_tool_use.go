package hooks

import (
	"fmt"

	"claude-go/agent/harness/tools"
	"claude-go/api"
)

// PermissionHook：权限检查。
// 接收参数：toolName string, args map[string]any
//   - bash：命中黑名单直接拦截
//   - write_file/edit_file：路径逃出 WorkDir 时弹窗询问用户
func PermissionHook(args ...any) HookResult {
	tc, _ := args[0].(api.ToolResult)
	toolName := tc.Function.Name
	argv := tc.Function.Arguments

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
//	tc ToolResult
func LogHook(args ...any) HookResult {
	tc, _ := args[0].(api.ToolResult)
	fmt.Printf("[HOOK] %s %s\n", tc.Function.Name, tc.Function.Arguments)
	return HookResult{}
}
