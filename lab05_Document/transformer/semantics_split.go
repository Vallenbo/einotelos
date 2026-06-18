package main

// 语义分割演示：根据文本语义相似度而非固定长度来切分文档。
// 传统按字符数切分会切断完整语义段落，导致下游检索和生成质量下降。
// 语义分割器先按分隔符粗切，再通过 embedding 计算相邻片段的语义差异，
// 差异超过百分位阈值时切断，从而让每个分块都保持主题内聚。

import (
	"context"
	"fmt"
	"log"
	"os"

	semantic "github.com/cloudwego/eino-ext/components/document/transformer/splitter/semantic"
	ark "github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino/schema"
)

// main02 避免与同目录下其他 main 冲突
func main02() {
	ctx := context.Background()

	// 创建语义分割所需的 embedding 模型 —— 语义分割器内部需计算相邻片段的向量相似度
	// 必须使用支持 embedding 的模型端点，不能是纯文本对话模型
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("ARK_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建 Embedder 失败: %v", err)
	}

	// 配置语义分割器
	// Percentile: 设为 0.7 意味着"相邻片段语义差异超过 70% 样本"时才切断，比默认 0.9 更激进
	// BufferSize: 为 1 则在计算 embedding 时各拼接前后各 1 块，让边界判断更平滑
	// MinChunkSize: 小于 50 字符的碎片会被合并到相邻块，避免产生无意义短块
	splitter, err := semantic.NewSplitter(ctx, &semantic.Config{
		Embedding:    embedder,
		Percentile:   0.7,
		BufferSize:   1,
		MinChunkSize: 50,
		Separators:   []string{"\\n", ".", "?", "!"},
	})
	if err != nil {
		log.Fatalf("创建分割器失败: %v", err)
	}

	// 准备测试文档：每段谈论不同主题，便于观察语义分割是否能正确切分
	doc := &schema.Document{
		Content: `
		第一段：Go 语言是 Google 开发的一门编程语言。它具有并发支持、静态类型、快速编译等特点。

		第二段：Go 语言广泛应用于云计算、微服务、DevOps 等领域。许多知名公司都使用 Go 语言开发核心服务。

		第三段：Go 语言的并发模型基于 CSP 理论，通过 goroutine 和 channel 实现轻量级并发。

		第四段：Go 语言的工具链包括编译器、格式化工具、测试工具等，都集成在 go 命令中。
		`,
		MetaData: map[string]any{
			"source": "go_intro.txt",
		},
	}

	// Transform 会对输入文档列表逐一处理，返回语义分块结果
	chunks, err := splitter.Transform(ctx, []*schema.Document{doc})
	if err != nil {
		log.Fatalf("分割文档失败: %v", err)
	}

	fmt.Printf("原文长度: %d 字符\\n", len(doc.Content))
	fmt.Printf("分割成 %d 块\\n\\n", len(chunks))

	for i, chunk := range chunks {
		fmt.Printf("=== 块 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", chunk.Content)
		fmt.Printf("长度: %d 字符\\n\\n", len(chunk.Content))
	}
}
