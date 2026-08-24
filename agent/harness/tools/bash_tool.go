package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// RunBash 执行 shell 命令，返回输出字符串（带安全拦截与超时）
func RunBash(command string) string {
	dangerous := []string{"rm -rf /", "sudo", "shutdown", "reboot", "> /dev/"}
	for _, d := range dangerous {
		if strings.Contains(command, d) {
			return "Error: Dangerous command blocked"
		}
	}

	// 用 ctx 实现 120s 超时（等价于 Python 的 timeout=120）
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	// 等价于 shell=True + cwd=os.getcwd()
	cmd := exec.CommandContext(ctx, "cmd", "/C", command) // Windows: cmd /C
	// 如果是 Linux/macOS 部署，改成：
	// cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir, _ = os.Getwd()

	out, err := cmd.CombinedOutput() // stdout+stderr 合并，等价于 (r.stdout+r.stderr)
	if err != nil {
		// 先判断是否超时
		if ctx.Err() == context.DeadlineExceeded {
			return "Error: Timeout (120s)"
		}
		return fmt.Sprintf("Error: %v", err)
	}

	result := strings.TrimSpace(string(out))
	if result == "" {
		return "(no output)"
	}
	// 截断 50000（rune 安全截断，避免中文截断乱码）
	const maxLen = 50000
	if len([]rune(result)) > maxLen {
		result = string([]rune(result)[:maxLen])
	}
	return result
}
