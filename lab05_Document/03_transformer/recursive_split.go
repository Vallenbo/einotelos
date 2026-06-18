package main

// 递归字符分割演示：按优先级递降的分隔符列表递归地切分文档，直到每块不超过 ChunkSize。
// 适合处理层级结构化文本（如章节 > 段落 > 句子），先尝试按段落切，段落太长再按句子切。
// OverlapSize 让相邻块保留部分重叠，避免关键上下文恰好落在切分边界上丢失。

import (
	"context"
	"fmt"
	"log"

	recursive "github.com/cloudwego/eino-ext/components/document/transformer/splitter/recursive"
	"github.com/cloudwego/eino/schema"
)

// main01 避免与同目录下其他 main 冲突
func main01() {
	ctx := context.Background()

	// 创建递归分割器
	// ChunkSize=500：LLM 上下文窗口有限，块过大会浪费 token 且超出 embedding 模型的最大输入长度
	// OverlapSize=50：相邻块之间共享 50 字符，确保被切断的句子能在下一块找回上文
	// KeepType=None：分割后丢弃分隔符本身，避免污染语义（分隔符是结构标记而非内容）
	splitter, err := recursive.NewSplitter(ctx, &recursive.Config{
		ChunkSize:   500,
		OverlapSize: 50,
		Separators:  []string{"\\n", ".", "?", "!"},
		KeepType:    recursive.KeepTypeNone,
	})
	if err != nil {
		log.Fatalf("创建分割器失败: %v", err)
	}

	// 长文本包含多个独立主题段落，模拟实际 RAG 场景中的知识库文档
	longText := `
	Go 语言是 Google 开发的一门编程语言。它具有以下特点：

	1. 并发支持：Go 内置了 goroutine 和 channel，让并发编程变得简单。
	2. 静态类型：在编译时进行类型检查，减少运行时错误。
	3. 快速编译：编译速度快，提升开发效率。
	4. 简洁语法：语法简单清晰，易于学习和维护。
	5. 标准库丰富：提供了完善的标准库，覆盖常见需求。

	Go 广泛应用于云计算、微服务、DevOps 等领域。许多知名公司如 Google、Uber、Docker 等都使用 Go 语言开发核心服务。

	Go 语言的并发模型基于 CSP（Communicating Sequential Processes）理论，通过 goroutine 和 channel 实现轻量级并发。
	每个 goroutine 只占用几 KB 的内存，可以轻松创建成千上万个 goroutine。

	Go 语言的工具链包括编译器、格式化工具、测试工具等，都集成在 go 命令中，使用非常方便。
	`

	doc := &schema.Document{
		Content: longText,
		MetaData: map[string]any{
			"source": "go_intro.txt",
			"title":  "Go 语言简介",
		},
	}

	chunks, err := splitter.Transform(ctx, []*schema.Document{doc})
	if err != nil {
		log.Fatalf("分割文档失败: %v", err)
	}

	fmt.Printf("原文长度: %d 字符\\n", len(longText))
	fmt.Printf("分割成 %d 块\\n\\n", len(chunks))

	for i, chunk := range chunks {
		fmt.Printf("=== 块 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", chunk.Content)
		fmt.Printf("长度: %d 字符\\n", len(chunk.Content))
		fmt.Printf("元数据: %v\\n\\n", chunk.MetaData)
	}
}
