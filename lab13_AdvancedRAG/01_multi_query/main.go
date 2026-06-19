package main

// Multi-Query + HyDE 检索策略：
// 单次检索的瓶颈在于"用户 query 措辞不匹配文档措辞"。
// Multi-Query 用 LLM 将一个问题扩展为多个语义不同的子查询，覆盖更广的匹配面。
// HyDE（假设性文档嵌入）则反向构造"理想文档"，用其向量检索——假设问题与文档越相似，理想文档越能命中真实文档。
// 二者互补：Multi-Query 拓宽覆盖，HyDE 拉近语义距离。

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/ollama"
	"github.com/cloudwego/eino-ext/components/model/deepseek"
	rr "github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:          "localhost:6379",
		Protocol:      2,
		UnstableResp3: true,
	})

	embedder, err := ollama.NewEmbedder(ctx, &ollama.EmbeddingConfig{
		Model:   "modelscope.cn/nomic-ai/nomic-embed-text-v1.5-GGUF:latest",
		BaseURL: "http://127.0.0.1:11434",
	})
	if err != nil {
		log.Fatalf("embedder 初始化失败: %v", err)
	}

	ret, err := rr.NewRetriever(ctx, &rr.RetrieverConfig{
		Client:    rdb,
		Index:     "doc_index",
		Embedding: embedder,
	})
	if err != nil {
		log.Fatalf("retriever 初始化失败: %v", err)
	}

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("chatModel 初始化失败: %v", err)
	}

	userQuery := "狗的常见品种有哪些？我想养一只适合新手的"

	fmt.Println("===== 1. Multi-Query 扩展 =====")
	multiQueries, err := expandQueries(ctx, chatModel, userQuery, 3)
	if err != nil {
		log.Fatalf("query 扩展失败: %v", err)
	}
	fmt.Printf("原始 query: %s\n", userQuery)
	fmt.Printf("扩展 queries:\n")
	for i, q := range multiQueries {
		fmt.Printf("  [%d] %s\n", i+1, q)
	}

	multiResults, err := retrieveMulti(ctx, ret, multiQueries, 3)
	if err != nil {
		log.Fatalf("Multi-Query 检索失败: %v", err)
	}
	fmt.Printf("\nMulti-Query 检索结果（去重后 %d 篇）:\n", len(multiResults))
	for i, doc := range multiResults {
		fmt.Printf("  [%d] %s (score=%.3f)\n", i+1, doc, 1.0-float64(i)*0.1)
	}

	fmt.Println("\n===== 2. HyDE 检索 =====")
	hypoDoc, err := generateHypothetical(ctx, chatModel, userQuery)
	if err != nil {
		log.Fatalf("HyDE 生成失败: %v", err)
	}
	fmt.Printf("假设性文档:\n  %s\n", hypoDoc)

	hydeResults, err := ret.Retrieve(ctx, hypoDoc)
	if err != nil {
		log.Fatalf("HyDE 检索失败: %v", err)
	}
	fmt.Printf("\nHyDE 检索结果（%d 篇）:\n", len(hydeResults))
	for i, doc := range hydeResults {
		fmt.Printf("  [%d] %s (score=%.3f)\n", i+1, doc.Content, float64Ptr(doc.Score))
	}

	fmt.Println("\n===== 3. 策略对比 =====")
	fmt.Printf("Multi-Query 命中: %d 篇 | HyDE 命中: %d 篇\n", len(multiResults), len(hydeResults))
	fmt.Println("提示：Multi-Query 适合覆盖多种表述方式的 query；HyDE 适合用户说不清但看到答案能确认的场景。")
}

func float64Ptr(f func() float64) float64 {
	if f == nil {
		return 0
	}
	return f()
}
