package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/cloudwego/eino/schema"
)

// handleChat 处理普通对话（非流式）。
func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, ChatResponse{Error: "无效的请求"})
		return
	}

	ctx := r.Context()
	messages := s.buildMessages(req, "你是一个友好的 AI 学习助手，回答简洁清晰。")

	response, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		writeJSON(w, ChatResponse{Error: err.Error()})
		return
	}

	writeJSON(w, ChatResponse{Content: response.Content})
}

// handleChatStream 处理流式对话（SSE）。
// 服务端逐 token 推送，前端可以边接收边展示，体验更流畅。
func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "无效的请求", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()

	systemPrompt := "你是一个友好的 AI 学习助手，回答简洁清晰。"
	if req.Mode == "code" {
		systemPrompt = "你是编程助手，代码用markdown代码块，解释简洁。"
	} else if req.Mode == "translate" {
		systemPrompt = "翻译助手：中文翻英文，英文翻中文，只输出译文。"
	}

	messages := s.buildMessages(req, systemPrompt)

	stream, err := s.chatModel.Stream(ctx, messages)
	if err != nil {
		fmt.Fprintf(w, "data: {\"error\": \"%s\"}\n\n", err.Error())
		flusher.Flush()
		return
	}
	defer stream.Close()

	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		if chunk != nil && chunk.Content != "" {
			data, _ := json.Marshal(map[string]string{"content": chunk.Content})
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}

	fmt.Fprintf(w, "data: {\"done\": true}\n\n")
	flusher.Flush()
}

// handleCode 代码助手。
// 本质是用代码助手的 system prompt 调普通对话，复用 handleChatWithPrompt。
func (s *Server) handleCode(w http.ResponseWriter, r *http.Request) {
	s.handleChatWithPrompt(w, r, "你是编程助手，代码用markdown代码块，解释简洁。")
}

// handleTranslate 翻译助手。
func (s *Server) handleTranslate(w http.ResponseWriter, r *http.Request) {
	s.handleChatWithPrompt(w, r, "翻译助手：中文翻英文，英文翻中文，只输出译文。")
}

// handleChatWithPrompt 使用指定 system prompt 处理对话。
// 避免 handleCode 和 handleTranslate 重复编写相同的 handler 逻辑。
func (s *Server) handleChatWithPrompt(w http.ResponseWriter, r *http.Request, systemPrompt string) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, ChatResponse{Error: "无效的请求"})
		return
	}

	ctx := r.Context()
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(req.Message),
	}

	response, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		writeJSON(w, ChatResponse{Error: err.Error()})
		return
	}

	writeJSON(w, ChatResponse{Content: response.Content})
}
