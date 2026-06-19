package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/callbacks"
	einoRetriever "github.com/cloudwego/eino/components/retriever"
	callbacksHelper "github.com/cloudwego/eino/utils/callbacks"

	"github.com/cloudwego/eino-ext/components/embedding/ollama"
	rr "github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// 1) Redis client
	rdb := redis.NewClient(&redis.Options{
		Addr:          "localhost:6379",
		Protocol:      2,
		UnstableResp3: true,
	})

	// 2) Embedder：将 query 转为向量，Retriever 通过公共 Option 接收 Embedder 实例。
	// 选择 Ollama 而非云端服务，是因为本地部署可避免网络延迟和数据隐私问题。
	embedder, err := ollama.NewEmbedder(ctx, &ollama.EmbeddingConfig{
		Model:   "modelscope.cn/nomic-ai/nomic-embed-text-v1.5-GGUF:latest",
		BaseURL: "http://127.0.0.1:11434",
	})
	if err != nil {
		panic(err)
	}

	// 3) Redis Retriever：基于 Redis 的向量检索实现。
	// Redis 同时支持向量索引和 KV 存储，适合中小规模知识库场景，省去额外部署向量数据库的成本。
	ret, err := rr.NewRetriever(ctx, &rr.RetrieverConfig{
		Client:    rdb,
		Index:     "doc_index",
		Embedding: embedder,
	})
	if err != nil {
		panic(err)
	}

	// 4) Callback：把检索变"可观测"
	handler := &callbacksHelper.RetrieverCallbackHandler{
		OnStart: func(ctx context.Context, info *callbacks.RunInfo, input *einoRetriever.CallbackInput) context.Context {
			log.Printf("[Retriever OnStart] query=%q", input.Query)
			return ctx
		},
		OnEnd: func(ctx context.Context, info *callbacks.RunInfo, output *einoRetriever.CallbackOutput) context.Context {
			log.Printf("[Retriever OnEnd] docs=%d", len(output.Docs))
			return ctx
		},
	}
	cb := callbacksHelper.NewHandlerHelper().Retriever(handler).Handler()

	// 5) 运行一次"检索增强"
	userQuery := "狗的常见品种有哪些？我想养一只适合新手的"
	pack, err := RetrieveAugment(
		ctx,
		ret,
		cb,
		userQuery,
		RetrievePolicy{
			TopK:           5,
			ScoreThreshold: 0.2,
			SubIndex:       "pet_kb", // 子索引用于隔离不同知识领域；若 Redis 中未建子索引，传空字符串即可。
		},
	)
	if err != nil {
		panic(err)
	}

	fmt.Println("=== RagPack ===")
	fmt.Println("original:", pack.OriginalQuery)
	fmt.Println("rewrite  :", pack.RewriteQuery)
	fmt.Println("has_kb   :", pack.HasKnowledge)
	fmt.Println("context  :\n", pack.Context)
}
