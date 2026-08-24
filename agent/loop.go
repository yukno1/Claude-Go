package agent

import (
	"context"
	"fmt"

	"claude-go/agent/harness/tools"
	"claude-go/api"
	"claude-go/api/ollama"
	"claude-go/hooks"
)

var roundsSinceTodo int = 0

func Loop(client *ollama.Client, cfg ollama.ChatConfig, messages *[]api.Message) {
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
		if len(resp.Message.ToolResults) == 0 {
			force := hooks.TriggerHooks(hooks.HookStop, messages)
			if (force != hooks.HookResult{}) {
				// # hook returned a message → inject it and continue
				*messages = append(*messages, api.Message{Role: "user", Content: force.Message})
				continue
			}
			return
		}

		handlers := tools.ToolHandlers(func(desc string) (string, error) {
			return SpawnSubagent(desc)
		})
		results := []api.Message{}
		used_todo := false
		for _, tc := range resp.Message.ToolResults {
			args := tc.Function.Arguments
			// if !tools.CheckPermission(tc.Function.Name, args) {
			// 	results = append(results, ollama.Message{Role: "tool", Content: "Permission denied."})
			// 	continue
			// }
			hooks.TriggerHooks(hooks.HookPreToolUse, tc)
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

			if tc.Function.Name == "todo_write" {
				fmt.Println(tc)
				used_todo = true
			}

			results = append(results, api.Message{
				Role:    "tool",
				Content: output,
			})
		}

		if used_todo {
			roundsSinceTodo = 0
		} else {
			roundsSinceTodo++
		}
		if roundsSinceTodo >= 3 {
			results = append(results, api.Message{
				Role:    "user",
				Content: "<reminder>Update your todos.</reminder>"},
			)
			roundsSinceTodo = 0
		}

		*messages = append(*messages, results...)

	}
}
