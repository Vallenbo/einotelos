// Package server 提供 HTTP 服务层。
// 负责注册路由、解析请求、调用下层组件（LLM、RAG、Tools）、输出响应。
// 不包含业务逻辑，仅做编排和协议转换。
package server

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/einox/config"
	"github.com/NuyoahCh/einotelos/einox/llm"
	"github.com/NuyoahCh/einotelos/einox/rag"
	"github.com/NuyoahCh/einotelos/einox/tools"
)

//go:embed static/*
var staticFiles embed.FS

// Server HTTP 服务。
// 持有 ChatModel（对话）、SimpleRAG（知识库）、Tools（工具）三个核心组件。
type Server struct {
	config    *config.Config
	chatModel *llm.ChatModel
	rag       *rag.SimpleRAG
	tools     []tool.BaseTool
}

// New 创建 Server 实例，初始化所有组件。
// 使用 MockEmbedder 而非真实 ARK Embedder，因为开发阶段不需要真实的向量化服务。
func New(cfg *config.Config) (*Server, error) {
	ctx := context.Background()

	chatModel, err := llm.NewChatModel(ctx, &cfg.ARK)
	if err != nil {
		return nil, fmt.Errorf("创建模型失败: %w", err)
	}

	mockEmbedder := rag.NewMockEmbedder(128)
	simpleRAG := rag.NewSimpleRAG(mockEmbedder, cfg.RAG.TopK)

	defaultKnowledge := []string{
		`Eino 是字节跳动开源的 Go 语言 LLM 应用开发框架。主要特点：组件化设计、工作流编排（Chain/Graph）、流式支持、回调机制。`,
		`RAG（检索增强生成）流程：文档分割 → 向量化 → 存储 → 检索 → 生成回答。`,
		`Go 语言特点：简洁、高效、原生支持并发（goroutine 和 channel）。`,
	}
	for _, k := range defaultKnowledge {
		simpleRAG.AddText(ctx, k, nil)
	}

	return &Server{
		config:    cfg,
		chatModel: chatModel,
		rag:       simpleRAG,
		tools:     tools.GetAllTools(),
	}, nil
}

// Run 启动 HTTP 服务，注册所有路由。
func (s *Server) Run(port int) error {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/chat/stream", s.handleChatStream)
	mux.HandleFunc("/api/knowledge/query", s.handleKnowledgeQuery)
	mux.HandleFunc("/api/knowledge/add", s.handleKnowledgeAdd)
	mux.HandleFunc("/api/knowledge/clear", s.handleKnowledgeClear)
	mux.HandleFunc("/api/tools", s.handleTools)
	mux.HandleFunc("/api/code", s.handleCode)
	mux.HandleFunc("/api/translate", s.handleTranslate)

	staticFS, _ := fs.Sub(staticFiles, "static")
	mux.Handle("/", http.FileServer(http.FS(staticFS)))

	return http.ListenAndServe(fmt.Sprintf(":%d", port), mux)
}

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

func (s *Server) buildMessages(req ChatRequest, systemPrompt string) []*schema.Message {
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
	}
	for _, h := range req.History {
		if h.Role == "user" {
			messages = append(messages, schema.UserMessage(h.Content))
		} else {
			messages = append(messages, schema.AssistantMessage(h.Content, nil))
		}
	}
	messages = append(messages, schema.UserMessage(req.Message))
	return messages
}

func writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
