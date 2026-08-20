package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	// "os"

	"claude-go/tools"
)

const defaultOllamaURL = "http://localhost:11434"

type ChatConfig struct {
	Model     string
	System    string
	Tools     []string
	MaxTokens int
}

func Config(Model string, opts ...ConfigOption) ChatConfig {
	c := ChatConfig{
		Model:     Model,
		System:    "You are a coding agent. Use bash to solve tasks. Act, don't explain.",
		Tools:     []string{},
		MaxTokens: 8000,
	}
	for _, opt := range opts {
		opt(&c)
	}
	return c
}

type ConfigOption func(*ChatConfig)

func WithMaxTokens(t int) ConfigOption       { return func(c *ChatConfig) { c.MaxTokens = t } }
func WithTools(tools []string) ConfigOption  { return func(c *ChatConfig) { c.Tools = tools } }
func WithSystemPrompt(s string) ConfigOption { return func(c *ChatConfig) { c.System = s } }

type Message struct {
	Role      string           `json:"role"`
	Content   string           `json:"content"`
	Thinking  string           `json:"thinking,omitempty"`
	ToolCalls []tools.ToolCall `json:"tool_calls,omitempty"`
}

type Response struct {
	Model              string    `json:"model"`
	CreatedAt          time.Time `json:"created_at"`
	Message            Message   `json:"message"`
	Done               bool      `json:"done"`
	TotalDuration      int64     `json:"total_duration"`
	LoadDuration       int       `json:"load_duration"`
	PromptEvalCount    int       `json:"prompt_eval_count"`
	PromptEvalDuration int       `json:"prompt_eval_duration"`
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

// ollamaError 是 Ollama 在非 2xx 时返回的错误体
type ollamaError struct {
	Error string `json:"error"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

// Option 用于函数式配置
type ClientOption func(*Client)

func WithTimeout(d time.Duration) ClientOption { return func(c *Client) { c.http.Timeout = d } }
func WithBaseURL(u string) ClientOption        { return func(c *Client) { c.baseURL = u } }

// NewClient 创建 client，提供默认值
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		baseURL: defaultOllamaURL,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// Chat 发送一次非流式对话请求
func (c *Client) Chat(ctx context.Context, cfg ChatConfig, messages *[]Message) (*Response, error) {
	if len(*messages) == 0 {
		*messages = append(*messages, Message{
			Role:    "system",
			Content: cfg.System,
		})
	}

	tools, err := tools.ResolveTools(cfg.Tools) // ← 名字解析成定义
	if err != nil {
		return nil, err
	}

	req := request{
		Model:    cfg.Model,
		Messages: *messages,
		Stream:   false,
		Tools:    tools,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(
		ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		var oe ollamaError
		_ = json.NewDecoder(httpResp.Body).Decode(&oe)
		return nil, fmt.Errorf("ollama %d: %s", httpResp.StatusCode, oe.Error)
	}

	var resp Response
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &resp, nil
}

// ChatStream 发送流式请求，逐条返回 Response（done=true 为最后一条）
// func (c *Client) ChatStream(ctx context.Context, req Request, onChunk func(Response) error) error {
// 	req.Stream = true
// 	body, err := json.Marshal(req)
// 	if err != nil {
// 		return fmt.Errorf("marshal request: %w", err)
// 	}

// 	httpReq, err := http.NewRequestWithContext(
// 		ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body),
// 	)
// 	if err != nil {
// 		return fmt.Errorf("build request: %w", err)
// 	}
// 	httpReq.Header.Set("Content-Type", "application/json")

// 	httpResp, err := c.http.Do(httpReq)
// 	if err != nil {
// 		return fmt.Errorf("do request: %w", err)
// 	}
// 	defer httpResp.Body.Close()

// 	if httpResp.StatusCode != http.StatusOK {
// 		var oe ollamaError
// 		_ = json.NewDecoder(httpResp.Body).Decode(&oe)
// 		return fmt.Errorf("ollama %d: %s", httpResp.StatusCode, oe.Error)
// 	}

// 	dec := json.NewDecoder(httpResp.Body)
// 	for {
// 		var resp Response
// 		if err := dec.Decode(&resp); err != nil {
// 			if err == io.EOF {
// 				return nil
// 			}
// 			return fmt.Errorf("decode stream: %w", err)
// 		}
// 		if err := onChunk(resp); err != nil {
// 			return err
// 		}
// 		if resp.Done {
// 			return nil
// 		}
// 	}
// }
