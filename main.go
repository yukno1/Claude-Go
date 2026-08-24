package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"claude-go/agent"
	"claude-go/agent/harness/tools"
	"claude-go/api"
	"claude-go/api/ollama"
	"claude-go/hooks"
)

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

	SYSTEM := fmt.Sprintf("You are a coding agent at %s. Before starting any multi-step task, use todo_write to plan your steps. Update status as you go.", wd)
	toolNames := []string{
		"bash",
		"todo_write",
		"read_file",
		"write_file",
		"edit_file",
		"glob",
		"task",
	}
	cfg := ollama.Config(
		"qwen3.5:9b",
		ollama.WithSystemPrompt(SYSTEM),
		ollama.WithTools(toolNames),
		ollama.WithMaxTokens(8000),
	)

	history := []api.Message{}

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
		history = append(history, api.Message{
			Role:    "user",
			Content: query,
		})
		agent.Loop(client, cfg, &history)
		resp := history[len(history)-1]
		fmt.Printf("> [%s] ", resp.Role)
		fmt.Println(resp.Content)
	}
}
