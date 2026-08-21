package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"claude-go/api/ollama"
	"claude-go/hooks"
	"claude-go/tools"
)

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
			force := hooks.TriggerHooks(hooks.HookStop, messages)
			if (force != hooks.HookResult{}) {
				// # hook returned a message → inject it and continue
				*messages = append(*messages, ollama.Message{Role: "user", Content: force.Message})
				continue
			}
			return
		}

		handlers := tools.ToolHandlers()
		results := []ollama.Message{}
		for _, tc := range resp.Message.ToolCalls {
			args, _ := tc.Function.Arguments.(map[string]any)
			if !tools.CheckPermission(tc.Function.Name, args) {
				results = append(results, ollama.Message{Role: "tool", Content: "Permission denied."})
				continue
			}
			var output string
			if h, ok := handlers[tc.Function.Name]; ok {
				out, err := h(args)
				if err != nil {
					output = "Error: " + err.Error()
				} else {
					output = out
				}
			} else {
				output = "Error: unknown tool " + tc.Function.Name
			}
			hooks.TriggerHooks(hooks.HookPostToolUse, tc, output)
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
	tools.WorkDir = wd
	reader := bufio.NewReader(os.Stdin)

	client := ollama.NewClient()

	hooks.RegisterHook(hooks.HookUserPromptSubmit, hooks.ContextInjectHook)
	hooks.RegisterHook(hooks.HookPreToolUse, hooks.PermissionHook)
	hooks.RegisterHook(hooks.HookPreToolUse, hooks.LogHook)
	hooks.RegisterHook(hooks.HookPostToolUse, hooks.LargeOutputHook)
	hooks.RegisterHook(hooks.HookStop, hooks.SummaryHook)

	SYSTEM := fmt.Sprintf("You are a coding agent at %s. Use bash to solve tasks. Act, don't explain.", wd)
	toolNames := []string{
		"bash",
		"read_file",
		"write_file",
		"edit_file",
		"glob",
	}
	cfg := ollama.Config(
		"qwen3:4b",
		ollama.WithSystemPrompt(SYSTEM),
		ollama.WithTools(toolNames),
		ollama.WithMaxTokens(8000),
	)

	history := []ollama.Message{}

	print("Enter a question, press Enter to send. Type q to quit.\n")

	for {
		print("> ")
		query, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("读取失败：", err)
			continue
		}
		query = strings.TrimSpace(query)
		if query == "q" {
			break
		}
		hooks.TriggerHooks(hooks.HookUserPromptSubmit, query)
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
