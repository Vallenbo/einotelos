package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cloudwego/eino/schema"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/config"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/ingestion"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/llm"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/rag"
	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/retrieval"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("❌ 加载配置失败: %v", err)
	}
	if cfg.LLM.ApiKey == "" {
		log.Fatal("❌ 请在 config.yaml 中设置 llm.api_key")
	}

	chatModel, err := llm.NewChatModel(ctx, &cfg.LLM)
	if err != nil {
		log.Fatalf("❌ 创建 ChatModel 失败: %v", err)
	}

	embedder := ingestion.NewSimpleEmbedder(cfg.Ingest.EmbedDim)

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("📥 场景 A：文档摄入（Document Ingestion）")
	fmt.Println(strings.Repeat("=", 60))

	ingester := ingestion.NewDocumentIngester(embedder)
	ingester.IngestSampleData(ctx)

	store := ingester.GetStore()
	fmt.Printf("知识库文档总数: %d\n\n", store.Count())

	retriever := retrieval.NewHybridRetriever(embedder, store)
	retriever.InitKeywordIndex(ingester.GetAllDocs())

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🔍 场景 B：基础问答（向量语义检索）")
	fmt.Println(strings.Repeat("=", 60))

	convRAG := rag.NewConversationalRAG(chatModel, embedder, store)

	query1 := "什么是 Transformer 架构？它的核心组件有哪些？"
	fmt.Printf("用户提问: %s\n\n", query1)

	resp1, err := convRAG.Query(ctx, query1, nil)
	if err != nil {
		log.Printf("查询失败: %v", err)
	} else {
		fmt.Printf("改写后查询: %s\n", resp1.RewriteQuery)
		fmt.Printf("命中来源数: %d\n", len(resp1.Sources))
		fmt.Printf("\n回答:\n%s\n\n", resp1.Answer)
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("🔀 场景 C：混合检索对比（向量 vs 关键词 vs RRF 融合）")
	fmt.Println(strings.Repeat("=", 60))

	query2 := "RAG 系统的工作流程"

	vecDocs, _ := retriever.VectorSearch(ctx, query2, 3)
	fmt.Println("--- 向量检索结果 ---")
	for i, doc := range vecDocs {
		fmt.Printf("  [%d] %s (score=%.3f)\n", i+1, getDocTitle(doc), doc.Score)
	}

	kwDocs, _ := retriever.KeywordSearch(ctx, query2, 3)
	fmt.Println("\n--- 关键词检索结果 ---")
	for i, doc := range kwDocs {
		fmt.Printf("  [%d] %s (score=%.4f)\n", i+1, getDocTitle(doc), doc.Score)
	}

	hybridDocs, _ := retriever.HybridSearch(ctx, query2, 3)
	fmt.Println("\n--- 混合检索结果（RRF 融合）---")
	for i, doc := range hybridDocs {
		fmt.Printf("  [%d] %s (score=%.3f)\n", i+1, getDocTitle(doc), doc.Score)
	}

	fmt.Printf("\n用户提问: %s\n\n", query2)
	resp2, err := convRAG.Query(ctx, query2, nil)
	if err != nil {
		log.Printf("查询失败: %v", err)
	} else {
		fmt.Printf("回答:\n%s\n\n", resp2.Answer)
	}

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("💬 场景 D：会话式问答（多轮对话 + 上下文理解）")
	fmt.Println(strings.Repeat("=", 60))

	query3 := "什么是 RAG？"
	fmt.Printf("【第 1 轮】用户: %s\n", query3)
	resp3, _ := convRAG.Query(ctx, query3, nil)
	fmt.Printf("AI: %s\n\n", summary(resp3.Answer, 200))

	query4 := "它主要解决了 LLM 的什么问题？"
	history := []*schema.Message{
		schema.UserMessage(query3),
		schema.AssistantMessage(resp3.Answer, nil),
	}
	fmt.Printf("【第 2 轮】用户: %s\n", query4)
	resp4, _ := convRAG.Query(ctx, query4, history)
	fmt.Printf("AI: %s\n\n", summary(resp4.Answer, 200))

	query5 := "那么在实际部署中需要注意哪些参数设置？"
	history = append(history,
		schema.UserMessage(query4),
		schema.AssistantMessage(resp4.Answer, nil),
	)
	fmt.Printf("【第 3 轮】用户: %s\n", query5)
	resp5, _ := convRAG.Query(ctx, query5, history)
	fmt.Printf("AI: %s\n\n", summary(resp5.Answer, 200))

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("✅ RAG 系统演示完成")
	fmt.Println(strings.Repeat("=", 60))
}

func getDocTitle(doc *einoxrag.Document) string {
	if doc.MetaData != nil {
		if title, ok := doc.MetaData["title"].(string); ok {
			return title
		}
	}
	if len(doc.ID) > 8 {
		return doc.ID[:8] + "..."
	}
	return doc.ID
}

func summary(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n]) + "..."
}
