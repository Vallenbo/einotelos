// Package llm 提供大语言模型（LLM）的封装和实现。
// 包含基于火山引擎 ARK API 的自实现 ChatModel，以及供上层使用的门面包装。
// 选择自实现而非直接使用 eino-ext 的 ARK 模型，是为了展示 ChatModel 接口的全貌，
// 方便学习 Eino 组件化设计的核心思想。
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/config"
)

// ARKChatModel 基于火山引擎 ARK API 的 ChatModel 实现。
// 直接通过 HTTP 调用 ARK 的 /chat/completions 端点，而非使用 eino-ext 的封装。
// 这样做的目的是完整展示如何实现 Eino 的 model.ToolCallingChatModel 接口，包括：
// - Generate（同步生成）
// - Stream（SSE 流式生成）
// - BindTools（工具绑定）
type ARKChatModel struct {
	apiKey    string
	model     string
	baseURL   string
	client    *http.Client
	toolInfos []*schema.ToolInfo
}

// NewARKChatModel 创建 ARKChatModel 实例。
// 从 config.ARKConfig 读取 API Key、模型名和 BaseURL。
// 注意：apiKey 为空时直接返回错误，避免无效请求浪费资源。
func NewARKChatModel(ctx context.Context, cfg *config.ARKConfig) (*ARKChatModel, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("ARK API Key 不能为空")
	}

	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://ark.cn-beijing.volces.com/api/v3"
	}

	return &ARKChatModel{
		apiKey:  cfg.APIKey,
		model:   cfg.ChatModel,
		baseURL: baseURL,
		client:  &http.Client{},
	}, nil
}

// 以下类型映射 ARK API 的请求/响应格式。
// ARK API 兼容 OpenAI 的 Chat Completions 格式，消息中可能包含 tool_calls。
// 这些类型仅在此文件中使用，不对外暴露。

type arkMessage struct {
	Role       string        `json:"role"`
	Content    string        `json:"content,omitempty"`
	ToolCalls  []arkToolCall `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

type arkToolCall struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Function arkFunctionCall `json:"function"`
}

type arkFunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type arkTool struct {
	Type     string      `json:"type"`
	Function arkFunction `json:"function"`
}

type arkFunction struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

type arkRequest struct {
	Model    string       `json:"model"`
	Messages []arkMessage `json:"messages"`
	Tools    []arkTool    `json:"tools,omitempty"`
	Stream   bool         `json:"stream"`
}

type arkResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role      string        `json:"role"`
			Content   string        `json:"content"`
			ToolCalls []arkToolCall `json:"tool_calls,omitempty"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type arkStreamResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role      string        `json:"role"`
			Content   string        `json:"content"`
			ToolCalls []arkToolCall `json:"tool_calls,omitempty"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

// 以下三个方法实现 Eino 的 model.ToolCallingChatModel 接口。

// Generate 发送非流式请求，获取完整响应。
// 先转换 Eino 的 schema.Message 为 ARK 格式，再通过 HTTP POST 发送。
// 返回的 Message 中会携带 Token 用量统计（通过 ResponseMeta）。
func (m *ARKChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	arkMsgs := m.convertMessages(messages)

	req := arkRequest{
		Model:    m.model,
		Messages: arkMsgs,
		Stream:   false,
	}
	if len(m.toolInfos) > 0 {
		req.Tools = m.convertTools()
	}

	resp, err := m.doRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(resp.Choices) == 0 {
		return nil, errors.New("ARK 返回空响应")
	}

	choice := resp.Choices[0]
	result := &schema.Message{
		Role:    schema.RoleType(choice.Message.Role),
		Content: choice.Message.Content,
		ResponseMeta: &schema.ResponseMeta{
			Usage: &schema.TokenUsage{
				PromptTokens:     resp.Usage.PromptTokens,
				CompletionTokens: resp.Usage.CompletionTokens,
				TotalTokens:      resp.Usage.TotalTokens,
			},
		},
	}

	if len(choice.Message.ToolCalls) > 0 {
		result.ToolCalls = make([]schema.ToolCall, 0, len(choice.Message.ToolCalls))
		for _, tc := range choice.Message.ToolCalls {
			result.ToolCalls = append(result.ToolCalls, schema.ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: schema.FunctionCall{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
	}

	return result, nil
}

// Stream 发送流式请求，通过 SSE（Server-Sent Events）逐 token 返回。
// 使用 schema.Pipe 创建 StreamReader/StreamWriter 对，在 goroutine 中异步读取 HTTP 流。
// 这样做的好处是调用方可以立即拿到 StreamReader，边消费边等待后续数据。
func (m *ARKChatModel) Stream(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	arkMsgs := m.convertMessages(messages)

	req := arkRequest{
		Model:    m.model,
		Messages: arkMsgs,
		Stream:   true,
	}

	sr, sw := schema.Pipe[*schema.Message](10)

	go func() {
		defer sw.Close()
		if err := m.doStreamRequest(ctx, req, sw); err != nil {
			sw.Send(nil, err)
		}
	}()

	return sr, nil
}

// BindTools 绑定工具描述信息。
// 工具信息会在 Generate/Stream 时随请求发送给 ARK API，
// 让模型知道可以调用哪些工具、参数是什么。
func (m *ARKChatModel) BindTools(tools []*schema.ToolInfo) error {
	m.toolInfos = tools
	return nil
}

// --- 以下为内部辅助方法 ---

func (m *ARKChatModel) convertMessages(messages []*schema.Message) []arkMessage {
	arkMsgs := make([]arkMessage, 0, len(messages))
	for _, msg := range messages {
		arkMsg := arkMessage{
			Role:    string(msg.Role),
			Content: msg.Content,
		}
		if msg.ToolCallID != "" {
			arkMsg.ToolCallID = msg.ToolCallID
		}
		arkMsgs = append(arkMsgs, arkMsg)
	}
	return arkMsgs
}

func (m *ARKChatModel) convertTools() []arkTool {
	tools := make([]arkTool, 0, len(m.toolInfos))
	for _, info := range m.toolInfos {
		params := map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
			"required":   []string{},
		}
		tools = append(tools, arkTool{
			Type: "function",
			Function: arkFunction{
				Name:        info.Name,
				Description: info.Desc,
				Parameters:  params,
			},
		})
	}
	return tools
}

func (m *ARKChatModel) doRequest(ctx context.Context, req arkRequest) (*arkResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", m.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+m.apiKey)

	httpResp, err := m.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return nil, fmt.Errorf("ARK API 错误 [%d]: %s", httpResp.StatusCode, string(respBody))
	}

	var resp arkResponse
	if err := json.NewDecoder(httpResp.Body).Decode(&resp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return &resp, nil
}

func (m *ARKChatModel) doStreamRequest(ctx context.Context, req arkRequest, sw *schema.StreamWriter[*schema.Message]) error {
	body, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("序列化请求失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", m.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+m.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	httpResp, err := m.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("发送请求失败: %w", err)
	}
	defer httpResp.Body.Close()

	if httpResp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(httpResp.Body)
		return fmt.Errorf("ARK API 错误 [%d]: %s", httpResp.StatusCode, string(respBody))
	}

	// 逐行读取 SSE 流。
	// SSE 格式每行以 "data: " 开头，可能跨多次 Read 调用被截断，
	// 所以用 leftover 缓存上一个不完整的行，下次 Read 时拼接。
	reader := httpResp.Body
	buf := make([]byte, 4096)
	var leftover string

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := reader.Read(buf)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		data := leftover + string(buf[:n])
		lines := strings.Split(data, "\n")

		leftover = lines[len(lines)-1]
		lines = lines[:len(lines)-1]

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || line == "data: [DONE]" {
				continue
			}

			if strings.HasPrefix(line, "data: ") {
				jsonData := strings.TrimPrefix(line, "data: ")
				var streamResp arkStreamResponse
				if err := json.Unmarshal([]byte(jsonData), &streamResp); err != nil {
					continue
				}

				if len(streamResp.Choices) > 0 {
					delta := streamResp.Choices[0].Delta
					msg := &schema.Message{
						Role:    schema.RoleType(delta.Role),
						Content: delta.Content,
					}
					if sw.Send(msg, nil) {
						return nil
					}
				}
			}
		}
	}
}
