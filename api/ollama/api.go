package ollama

import (
	"claude-go/tools"
	"time"
)

type Message struct {
	Role        string             `json:"role"`
	Content     string             `json:"content"`
	Thinking    string             `json:"thinking,omitempty"`
	ToolResults []tools.ToolResult `json:"tool_calls,omitempty"`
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

// ---------- 最终发给 API 的请求（内部用）----------

type request struct {
	Model    string       `json:"model"`
	Messages []Message    `json:"messages"`
	Stream   bool         `json:"stream"`
	Tools    []tools.Tool `json:"tools,omitempty"`
}
