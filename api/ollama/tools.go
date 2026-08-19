package ollama

import "fmt"

type Tool struct {
	Type     string       `json:"type"` // 固定 "function"
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Arguments   any    `json:"arguments"` // JSON Schema 对象
}

// 注册表：名字 → 定义
var toolRegistry = map[string]Tool{
	"get_weather": {
		Type: "function",
		Function: ToolFunction{
			Name:        "get_weather",
			Description: "查询指定城市天气",
			Arguments: map[string]any{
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
			Description: "执行 shell 命令",
			Arguments: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{"type": "string"},
				},
				"required": []string{"command"},
			},
		},
	},
}

// 按名字列表解析成 Ollama 要的 []Tool
func resolveTools(names []string) ([]Tool, error) {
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
