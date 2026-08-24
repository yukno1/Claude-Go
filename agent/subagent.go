package agent

import (
	"context"
	"fmt"
	"os"

	"claude-go/agent/harness/tools"
	"claude-go/api"
	"claude-go/api/ollama"
)

var subToolNames = []string{
	"bash",
	"todo_write",
	"read_file",
	"write_file",
	"edit_file",
	"glob",
}

func SpawnSubagent(description string) (string, error) {
	fmt.Println("\n\033[35m[Subagent started]\033[0m")
	wd, _ := os.Getwd()
	SUB_SYSTEM := fmt.Sprintf("You are a coding agent at %s. Complete the given task, then return a concise final answer.", wd)
	cfg := ollama.Config(
		"ornith:9b",
		ollama.WithSystemPrompt(SUB_SYSTEM),
		ollama.WithTools(subToolNames),
		ollama.WithMaxTokens(8000),
	)
	client := ollama.NewClient()

	msgs := []api.Message{{Role: "user", Content: description}} // 全新 messages[]，不继承主对话

	return runSubagent(client, cfg, &msgs, 30) // 30 轮 safety limit
}

// runSubagent 执行 agent 循环，直到模型不再调用工具或达到 maxRounds 上限。
// 返回最后一条助手消息的文本内容。
func runSubagent(client *ollama.Client, cfg ollama.ChatConfig, messages *[]api.Message, maxRounds int) (string, error) {
	ctx := context.Background()
	for range maxRounds {
		resp, err := client.Chat(ctx, cfg, messages)
		if err != nil {
			return "", err
		}
		*messages = append(*messages, resp.Message)

		if len(resp.Message.ToolResults) == 0 {
			fmt.Println("\033[35m[Subagent done]\033[0m")
			return resp.Message.Content, nil
		}

		handlers := tools.ToolHandlers(nil)
		results := []api.Message{}
		for _, tc := range resp.Message.ToolResults {
			var output string
			if h, ok := handlers[tc.Function.Name]; ok {
				out, err := h(tc.Function.Arguments)
				if err != nil {
					output = "Error: " + err.Error()
				} else {
					output = out
				}
			} else {
				output = "Error: unknown tool " + tc.Function.Name
			}
			results = append(results, api.Message{Role: "tool", Content: output})
		}
		*messages = append(*messages, results...)
	}
	return "", fmt.Errorf("exceeded %d rounds", maxRounds)
}
