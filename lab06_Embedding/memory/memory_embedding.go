package main

// 内存向量存储 + RAG 演示：在内存中完成 Embedding、检索和增强生成全流程。
// 不使用外部向量数据库，适合原型验证和理解 RAG 核心原理。
// 关键设计：检索结果作为 System Prompt 的上下文注入 LLM，让模型基于知识库回答，
// 而非依赖自身的训练数据，从而回答模型训练后新增或私有领域的问题。

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("ARK_EMBEDDING_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建 Embedder 失败: %v", err)
	}

	// 知识库包含 Go 基础、并发和 Eino 框架三个主题，覆盖不同知识领域
	docs := []*schema.Document{
		{
			Content: "Go 语言由 Google 开发，2009年发布。它是一门静态类型、编译型语言。",
			MetaData: map[string]any{
				"source": "go_basics",
				"type":   "intro",
			},
		},
		{
			Content: "Go 的并发模型基于 CSP（通信顺序进程）。主要通过 goroutine 和 channel 实现。",
			MetaData: map[string]any{
				"source": "go_concurrency",
				"type":   "advanced",
			},
		},
		{
			Content: "Eino 是用 Go 开发的 AI 应用框架，提供了丰富的组件和灵活的编排能力。",
			MetaData: map[string]any{
				"source": "eino_intro",
				"type":   "framework",
			},
		},
	}

	// 逐个文档向量化并保存到内存切片（模拟向量数据库的存储过程）
	fmt.Println("=== 向量化文档 ===")
	var vectors [][]float64
	for _, doc := range docs {
		vec, err := embedder.EmbedStrings(ctx, []string{doc.Content})
		if err != nil {
			log.Fatalf("向量化失败: %v", err)
		}
		vectors = append(vectors, vec[0])
	}
	fmt.Printf("✅ 成功向量化 %d 个文档\\n\\n", len(vectors))

	// 查询与"Go 并发"相关，应检索到第 2 篇文档（Go 并发模型）
	query := "Go 语言的并发是如何实现的？"
	fmt.Printf("=== 检索: %s ===\\n", query)

	queryVec, err := embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		log.Fatalf("查询向量化失败: %v", err)
	}

	// 暴力计算所有文档与查询的余弦相似度，取 Top-2
	type docScore struct {
		doc   *schema.Document
		score float64
	}

	var scores []docScore
	for i, doc := range docs {
		similarity := cosineSimilarity(queryVec[0], vectors[i])
		scores = append(scores, docScore{doc: doc, score: similarity})
	}

	// 选择排序获取相似度最高的 2 个文档
	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[i].score < scores[j].score {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	topK := 2
	if len(scores) < topK {
		topK = len(scores)
	}

	retrievedDocs := make([]*schema.Document, topK)
	for i := 0; i < topK; i++ {
		retrievedDocs[i] = scores[i].doc
	}

	fmt.Printf("✅ 检索到 %d 个相关文档:\\n\\n", len(retrievedDocs))
	for i, doc := range retrievedDocs {
		fmt.Printf("文档 %d:\\n", i+1)
		fmt.Printf("  内容: %s\\n", doc.Content)
		fmt.Printf("  元数据: %v\\n\\n", doc.MetaData)
	}

	// 将检索到的文档拼接为 System Message 的上下文，让 LLM 基于事实回答而非猜测
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 失败: %v", err)
	}

	contextStr := ""
	for _, doc := range retrievedDocs {
		contextStr += doc.Content + "\\n"
	}

	messages := []*schema.Message{
		schema.SystemMessage(fmt.Sprintf("你是一个专业的技术助手。请基于以下知识回答用户问题：\\n\\n%s", contextStr)),
		schema.UserMessage(query),
	}

	fmt.Println("=== AI 回答（基于检索的知识）===")
	response, err := chatModel.Generate(ctx, messages)
	if err != nil {
		log.Fatalf("生成失败: %v", err)
	}

	fmt.Println(response.Content)
}

// 余弦相似度衡量两个向量方向的接近程度，取值范围 [-1, 1]，
// 值越接近 1 表示语义越相似。两个零向量视为完全不相似。
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
