package main

// Markdown 标题分割演示：利用 Markdown 自身的标题层级（#/##/###）作为自然分界点切分文档。
// 不同于按字符数切分，标题分割能保证每个分块对应一个完整的语义小节，
// 并且将标题结构提取到元数据中，便于下游检索理解文档的层次关系。

import (
	"context"
	"fmt"
	"log"

	markdown "github.com/cloudwego/eino-ext/components/document/transformer/splitter/markdown"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 标题分割器不依赖 ChunkSize，而是以标题为边界
	// Headers 映射将 Markdown 标记映射为元数据字段名，检索时可据此定位到具体层级
	// TrimHeaders=false：保留标题行在内容中，让 LLM 能读到完整的章节上下文
	splitter, err := markdown.NewHeaderSplitter(ctx, &markdown.HeaderConfig{
		Headers: map[string]string{
			"#":   "title",
			"##":  "section",
			"###": "subsection",
		},
		TrimHeaders: false,
	})
	if err != nil {
		log.Fatalf("创建分割器失败: %v", err)
	}

	// 嵌套标题结构的 Markdown 文档，用于验证分割器能否按标题层级正确分离
	markdownContent := `
# Go 语言简介

Go 语言是 Google 开发的一门编程语言。

## 特点

### 并发支持
Go 内置了 goroutine 和 channel，让并发编程变得简单。

### 静态类型
在编译时进行类型检查，减少运行时错误。

## 应用领域

Go 广泛应用于云计算、微服务、DevOps 等领域。
	`

	doc := &schema.Document{
		Content: markdownContent,
		MetaData: map[string]any{
			"source": "go_intro.md",
		},
	}

	chunks, err := splitter.Transform(ctx, []*schema.Document{doc})
	if err != nil {
		log.Fatalf("分割文档失败: %v", err)
	}

	fmt.Printf("原文长度: %d 字符\\n", len(markdownContent))
	fmt.Printf("分割成 %d 块\\n\\n", len(chunks))

	for i, chunk := range chunks {
		fmt.Printf("=== 块 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", chunk.Content)
		fmt.Printf("长度: %d 字符\\n\\n", len(chunk.Content))
	}
}
