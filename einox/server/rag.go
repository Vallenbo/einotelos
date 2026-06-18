package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/rag"
)

// KnowledgeRequest 添加知识的请求体。
type KnowledgeRequest struct {
	Content string `json:"content"`
}

// handleKnowledgeQuery 知识库查询。
// 先检索相似文档，再将检索结果作为上下文拼入 system prompt，让模型基于知识库回答。
func (s *Server) handleKnowledgeQuery(w http.ResponseWriter, r *http.Request) {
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

	ragContext, docs, err := s.rag.Query(ctx, req.Message)
	if err != nil {
		writeJSON(w, ChatResponse{Error: err.Error()})
		return
	}

	systemPrompt := fmt.Sprintf(`基于以下资料回答问题，资料不足请说明：\n%s`, ragContext)

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(req.Message),
	}

	response, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		writeJSON(w, ChatResponse{Error: err.Error()})
		return
	}

	content := response.Content
	if len(docs) > 0 {
		content += fmt.Sprintf("\n\n📎 参考了 %d 条知识", len(docs))
	}

	writeJSON(w, ChatResponse{Content: content})
}

// handleKnowledgeAdd 添加知识到知识库。
func (s *Server) handleKnowledgeAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req KnowledgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]interface{}{"success": false, "error": "无效的请求"})
		return
	}

	if strings.TrimSpace(req.Content) == "" {
		writeJSON(w, map[string]interface{}{"success": false, "error": "内容不能为空"})
		return
	}

	ctx := r.Context()
	if err := s.rag.AddText(ctx, req.Content, nil); err != nil {
		writeJSON(w, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}

	count := 0
	if store, ok := s.rag.GetStore().(*rag.MemoryVectorStore); ok {
		count = store.Count()
	}

	writeJSON(w, map[string]interface{}{"success": true, "count": count})
}

// handleKnowledgeClear 清空知识库。
// 直接创建新的 SimpleRAG 实例来重置，比逐个删除更简单可靠。
func (s *Server) handleKnowledgeClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.rag = rag.NewSimpleRAG(rag.NewMockEmbedder(128), s.config.RAG.TopK)
	writeJSON(w, map[string]interface{}{"success": true})
}
