package main

// 文本解析器演示：将纯文本 io.Reader 解析为 schema.Document。
// TextParser 是最简单的解析器实现，不依赖外部库，适合作为所有解析器的入门示例。
// 它几乎不做格式转换，主要用于统一不同来源的文本数据（内存字符串、标准输入等）为 Document 结构。

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"

	"github.com/cloudwego/eino/components/document/parser"
)

// main01 避免与同目录下其他 main 冲突
func Test_main01(t *testing.T) {
	ctx := context.Background()

	textParser := parser.TextParser{}

	textContent := "这是要解析的文本内容。\\n可以包含多行。"
	reader := strings.NewReader(textContent)

	// WithURI 虽不是必须，但 URI 会存入元数据供后续检索溯源使用，应养成传 URI 的习惯
	docs, err := textParser.Parse(ctx, reader, parser.WithURI("text://sample.txt"))
	if err != nil {
		log.Fatalf("解析失败: %v", err)
	}

	fmt.Printf("解析了 %d 个文档\\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("\\n=== 文档 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", doc.Content)
		fmt.Printf("元数据: %v\\n", doc.MetaData)
	}
}
