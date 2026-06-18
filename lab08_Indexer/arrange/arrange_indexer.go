package main

// 火山引擎 VikingDB Indexer 编排示例：将 Indexer 放入 compose.Chain 并使用 Callbacks 监控。
// 生产环境通常不直接调用 Indexer.Store，而是将其作为 Chain/Graph 的一环，
// 配合 Callbacks 实现日志、监控、链路追踪等可观测性需求。

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino/callbacks"
	einoIndexer "github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	callbacksHelper "github.com/cloudwego/eino/utils/callbacks"

	"github.com/cloudwego/eino-ext/components/indexer/volc_vikingdb"
)

func main() {
	ctx := context.Background()

	ak := os.Getenv("VIKING_AK")
	sk := os.Getenv("VIKING_SK")

	collectionName := "eino_test"

	// VikingDB 需要预先创建 collection 并定义好字段和向量维度
	// UseBuiltin=true 表示由 VikingDB 服务端自动完成向量化，客户端无需额外 Embedding
	// UseSparse=true 同时启用稀疏向量，提升检索精度（结合稠密向量的混合检索）
	cfg := &volc_vikingdb.IndexerConfig{
		Host:       "api-vikingdb.volces.com",
		Region:     "cn-beijing",
		AK:         ak,
		SK:         sk,
		Scheme:     "https",
		Collection: collectionName,
		EmbeddingConfig: volc_vikingdb.EmbeddingConfig{
			UseBuiltin: true,
			ModelName:  "bge-m3",
			UseSparse:  true,
		},
		AddBatchSize: 10,
	}

	volcIndexer, err := volc_vikingdb.NewIndexer(ctx, cfg)
	if err != nil {
		panic(err)
	}

	doc := &schema.Document{
		ID:      "mock_id_1",
		Content: "Indexer Lab: store docs with callbacks via compose chain",
	}
	volc_vikingdb.SetExtraDataFields(doc, map[string]interface{}{"extra_field_1": "mock_ext_abc"})
	volc_vikingdb.SetExtraDataTTL(doc, 1000)
	docs := []*schema.Document{doc}

	// Callback 在 Store 前后触发，适合埋点记录：OnStart 记录输入文档数，OnEnd 记录返回的 ID 列表
	handler := &callbacksHelper.IndexerCallbackHandler{
		OnStart: func(ctx context.Context, info *callbacks.RunInfo, input *einoIndexer.CallbackInput) context.Context {
			log.Printf("[Indexer OnStart] docs=%d, first=%q\n", len(input.Docs), input.Docs[0].Content)
			return ctx
		},
		OnEnd: func(ctx context.Context, info *callbacks.RunInfo, output *einoIndexer.CallbackOutput) context.Context {
			log.Printf("[Indexer OnEnd] ids=%v\n", output.IDs)
			return ctx
		},
	}
	helper := callbacksHelper.NewHandlerHelper().Indexer(handler).Handler()

	chain := compose.NewChain[[]*schema.Document, []string]()
	chain.AppendIndexer(volcIndexer)

	run, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}

	outIDs, err := run.Invoke(ctx, docs, compose.WithCallbacks(helper))
	if err != nil {
		panic(err)
	}

	fmt.Printf("store success, outIDs=%v\n", outIDs)
}
