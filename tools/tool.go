package tools

import (
	"fmt"
	"strings"
)

type Tool struct {
	Type     string       `json:"type"` // 固定 "function"
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"` // JSON Schema 对象
}

// ToolCall 用于解析 Ollama 响应中的 message.tool_calls
type ToolCall struct {
	Type     string           `json:"type"`
	Function ToolCallFunction `json:"function"`
}

type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments any    `json:"arguments"` // 模型实际传入的参数（对象或 JSON 字符串）
}

// 注册表：名字 → 定义
var toolRegistry = map[string]Tool{
	"get_weather": {
		Type: "function",
		Function: ToolFunction{
			Name:        "get_weather",
			Description: "查询指定城市天气",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"city": map[string]any{"type": "string"},
				},
				"required": []string{"city"},
			},
		},
	},
	"bash": {
		Type: "function",
		Function: ToolFunction{
			Name:        "bash",
			Description: "Run a shell command.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{"type": "string"},
				},
				"required": []string{"command"},
			},
		},
	},
	"read_file": {
		Type: "function",
		Function: ToolFunction{
			Name:        "read_file",
			Description: "Read file contents.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":  map[string]any{"type": "string"},
					"limit": map[string]any{"type": "integer"},
				},
				"required": []string{"path"},
			},
		},
	},
	"write_file": {
		Type: "function",
		Function: ToolFunction{
			Name:        "write_file",
			Description: "Write content to a file.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":    map[string]any{"type": "string"},
					"content": map[string]any{"type": "string"},
				},
				"required": []string{"path", "content"},
			},
		},
	},
	"edit_file": {
		Type: "function",
		Function: ToolFunction{
			Name:        "edit_file",
			Description: "Replace exact text in a file once.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path":     map[string]any{"type": "string"},
					"old_text": map[string]any{"type": "string"},
					"new_text": map[string]any{"type": "string"},
				},
				"required": []string{"path", "old_text", "new_text"},
			},
		},
	},
	"glob": {
		Type: "function",
		Function: ToolFunction{
			Name:        "glob",
			Description: "Find files matching a glob pattern.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"pattern": map[string]any{"type": "string"},
				},
				"required": []string{"pattern"},
			},
		},
	},
}

// 按名字列表解析成 Ollama 要的 []Tool
func ResolveTools(names []string) ([]Tool, error) {
	out := make([]Tool, 0, len(names))
	for _, n := range names {
		t, ok := toolRegistry[n]
		if !ok {
			return nil, fmt.Errorf("unknown tool: %s", n)
		}
		out = append(out, t)
	}
	return out, nil
}

type ToolHandler func(args map[string]any) (string, error)

func ToolHandlers() map[string]ToolHandler {
	return map[string]ToolHandler{
		"bash": func(args map[string]any) (string, error) {
			cmd, _ := args["command"].(string)
			return RunBash(cmd), nil
		},
		"read_file": func(args map[string]any) (string, error) {
			path, _ := args["path"].(string)
			limit := 0
			if v, ok := args["limit"].(float64); ok {
				limit = int(v)
			}
			out, err := RunRead(path, limit)
			return out, err
		},
		"write_file": func(args map[string]any) (string, error) {
			path, _ := args["path"].(string)
			content, _ := args["content"].(string)
			n, err := RunWrite(path, content)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("Wrote %d bytes to %s", n, path), nil
		},
		"edit_file": func(args map[string]any) (string, error) {
			ok, err := RunEdit(
				args["path"].(string),
				args["old_text"].(string),
				args["new_text"].(string),
			)
			if err != nil {
				return "", err
			}
			if !ok {
				return "Error: text not found", nil
			}
			return "Edited", nil
		},
		"glob": func(args map[string]any) (string, error) {
			pattern, _ := args["pattern"].(string)
			return RunGlob(pattern)
		},
	}
}

// checkDenyList 检查命令是否命中黑名单，返回非空字符串表示被拦截
func CheckDenyList(command string) string {
	for _, pattern := range DENY_LIST {
		if strings.Contains(command, pattern) {
			return fmt.Sprintf("Blocked: '%s' is on the deny list", pattern)
		}
	}
	return ""
}
