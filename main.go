package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"claude-go/api/ollama"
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

func agent_loop(client *ollama.Client, cfg ollama.ChatConfig, messages *[]ollama.Message) {
	ctx := context.Background()
	for {
		resp, err := client.Chat(ctx, cfg, messages)
		if err != nil {
			fmt.Println(err)
			continue
		}
		*messages = append(*messages, resp.Message)

		// if resp.stop_reason != "tool_use" {
		// 	return
		// }
		if len(resp.Message.ToolCalls) == 0 {
			return
		}

		results := []ollama.Message{}
		for _, tc := range resp.Message.ToolCalls {
			args, _ := tc.Function.Arguments.(map[string]any)
			cmd, _ := args["command"].(string)
			output := RunBash(cmd)
			results = append(results, ollama.Message{
				Role:    "tool",
				Content: output,
			})
		}
		*messages = append(*messages, results...)

	}
}

func main() {
	wd, _ := os.Getwd()
	SYSTEM := fmt.Sprintf("You are a coding agent at %s. Use bash to solve tasks. Act, don't explain.", wd)
	client := ollama.NewClient()
	cfg := ollama.Config("qwen3:4b", ollama.WithSystemPrompt(SYSTEM), ollama.WithMaxTokens(8000))
	history := []ollama.Message{}

	print("Enter a question, press Enter to send. Type q to quit.\n")
	var query string

	for {
		print("> ")
		fmt.Scan(&query)
		if query == "q" {
			break
		}
		history = append(history, ollama.Message{
			Role:    "user",
			Content: query,
		})
		agent_loop(client, cfg, &history)
		resp := history[len(history)-1]
		fmt.Printf("> [%s] ", resp.Role)
		fmt.Println(resp.Content)
	}
}
