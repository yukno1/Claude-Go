package tools

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var DENY_LIST = []string{
	// Linux 命令
	"rm -rf /", "sudo", "shutdown", "reboot", "mkfs", "dd if=", "> /dev/sda",
	// Windows 命令
	"rd /s /q", "del /f /q", "format"}

// PermissionRule 定义一条权限规则：Check 返回 true 表示违规
type PermissionRule struct {
	Tools   []string // 适用的工具名
	Check   func(args map[string]any) bool
	Message string // 违规时的提示
}

var PermissionRules = []PermissionRule{
	{
		Tools: []string{"write_file", "edit_file"},
		Check: func(args map[string]any) bool {
			path, _ := args["path"].(string)
			_, err := safePath(path) // 复用现有防目录穿越检查
			return err != nil        // 路径逃出 WorkDir 即违规
		},
		Message: "Writing outside workspace",
	},
	{
		Tools: []string{"bash"},
		Check: func(args map[string]any) bool {
			cmd, _ := args["command"].(string)
			for _, kw := range []string{"rm ", "> /etc/", "chmod 777"} {
				if strings.Contains(cmd, kw) {
					return true
				}
			}
			return false
		},
		Message: "Potentially destructive command",
	},
}

// CheckRules 遍历权限规则，返回命中的违规提示；无违规返回空字符串（等价 None）
func CheckRules(toolName string, args map[string]any) string {
	for _, rule := range PermissionRules {
		for _, t := range rule.Tools {
			if t == toolName && rule.Check(args) {
				return rule.Message
			}
		}
	}
	return ""
}

// 规则命中后，暂停等用户输入。
// AskUser 打印拦截原因并请求用户交互确认，返回 true 表示允许执行
func AskUser(toolName string, args map[string]any, reason string) bool {
	fmt.Printf("\n⚠  %s\n", reason)
	fmt.Printf("   Tool: %s(%v)\n", toolName, args)
	fmt.Print("   Allow? [y/N] ")

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return false // 读取失败（如 EOF）默认拒绝，安全优先
	}
	choice := strings.ToLower(strings.TrimSpace(line))
	return choice == "y" || choice == "yes"
}

// CheckPermission 工具执行前的统一权限闸门：
//
//	闸门1：bash 硬拒绝（黑名单命中直接拦截，不询问用户）
//	闸门2+3：权限规则命中 → 弹窗请求用户审批
//
// 返回 true 表示允许执行
func CheckPermission(toolName string, args map[string]any) bool {
	// 闸门 1: 硬拒绝
	if toolName == "bash" {
		if cmd, _ := args["command"].(string); cmd != "" {
			if reason := checkDenyList(cmd); reason != "" {
				fmt.Printf("\n⛔ %s\n", reason)
				return false
			}
		}
	}

	// 闸门 2 + 3: 规则匹配 → 用户审批
	if reason := CheckRules(toolName, args); reason != "" {
		if !AskUser(toolName, args, reason) {
			return false
		}
	}

	return true
}
