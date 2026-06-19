package server

// ChatRequest 对话请求体。
type ChatRequest struct {
	Message string           `json:"message"`
	History []HistoryMessage `json:"history,omitempty"`
	Mode    string           `json:"mode,omitempty"`
}

// HistoryMessage 对话历史中的单条消息。
type HistoryMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse 对话响应体。
type ChatResponse struct {
	Content string `json:"content"`
	Error   string `json:"error,omitempty"`
}
