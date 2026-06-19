package llm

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
