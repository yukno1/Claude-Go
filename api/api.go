package api

import (
	"time"
)

type Message struct {
	Role        string       `json:"role"`
	Content     string       `json:"content"`
	Thinking    string       `json:"thinking,omitempty"`
	ToolResults []ToolResult `json:"tool_calls,omitempty"`
}

type Response struct {
	Model              string    `json:"model"`
	CreatedAt          time.Time `json:"created_at"`
	Message            Message   `json:"message"`
	Done               bool      `json:"done"`
	DoneReason         string    `json:"done_reason"`
	TotalDuration      int64     `json:"total_duration"`
	LoadDuration       int64     `json:"load_duration"`
	PromptEvalCount    int       `json:"prompt_eval_count"`
	PromptEvalDuration int64     `json:"prompt_eval_duration"`
	EvalCount          int       `json:"eval_count"`
	EvalDuration       int64     `json:"eval_duration"`
}

// ---------- 工具定义（内部用）----------

type Tool struct {
	Type     string       `json:"type"` // 固定 "function"
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"` // JSON Schema 对象
}

// ToolResult 用于解析 Ollama 响应中的 message.tool_calls
type ToolResult struct {
	Type     string             `json:"type"`
	Function ToolResultFunction `json:"function"`
}

type ToolResultFunction struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"` // 模型实际传入的参数（对象或 JSON 字符串）
}

// ---------- 最终发给 API 的请求（内部用）----------

type Request struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Tools    []Tool    `json:"tools,omitempty"`
}
