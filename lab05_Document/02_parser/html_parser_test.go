package main

// HTML 解析器演示：从 HTML 中提取正文文本及其元数据（标题、描述、语言等）。
// Web 页面包含大量标签、脚本、样式等非内容噪音，直接使用会影响 embedding 质量。
// HTML Parser 通过选择器定位内容区域，并自动解析 <head> 中的元数据，保留文档的语义上下文。

import (
	"context"
	"fmt"
	"log"
	"strings"
	"testing"

	htmlparser "github.com/cloudwego/eino-ext/components/document/parser/html"
	"github.com/cloudwego/eino/components/document/parser"
)

// main02 避免与同目录下其他 main 冲突
func Test_main02(t *testing.T) {
	ctx := context.Background()

	// BodySelector 告知解析器只提取 <body> 内的文本，跳过 <head>/<script>/<style>
	// 不指定 Selector 则会提取全部文本，可能包含大量非内容元素
	htmlParser, err := htmlparser.NewParser(ctx, &htmlparser.Config{
		Selector: &htmlparser.BodySelector,
	})
	if err != nil {
		log.Fatalf("创建 HTML 解析器失败: %v", err)
	}

	// HTML 内容包含 <title>、<meta> 描述、<body> 正文，用于验证元数据提取和正文过滤
	htmlContent := `
	<html lang="zh-CN">
		<head>
			<meta charset="UTF-8">
			<meta name="description" content="这是一个示例文档">
			<title>示例文档</title>
		</head>
		<body>
			<h1>标题</h1>
			<p>这是段落内容。</p>
			<ul>
				<li>列表项 1</li>
				<li>列表项 2</li>
			</ul>
		</body>
	</html>
	`

	reader := strings.NewReader(htmlContent)
	docs, err := htmlParser.Parse(ctx, reader, parser.WithURI("https://example.com/page.html"))
	if err != nil {
		log.Fatalf("解析 HTML 失败: %v", err)
	}

	fmt.Printf("解析了 %d 个文档\\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("\\n=== 文档 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", doc.Content)
		fmt.Printf("元数据: %v\\n", doc.MetaData)

		// 从元数据中读取从 <head> 提取的文档属性，便于后续按标题/描述/语言检索过滤
		if title, ok := doc.MetaData[htmlparser.MetaKeyTitle].(string); ok {
			fmt.Printf("标题: %s\\n", title)
		}
		if desc, ok := doc.MetaData[htmlparser.MetaKeyDesc].(string); ok {
			fmt.Printf("描述: %s\\n", desc)
		}
		if lang, ok := doc.MetaData[htmlparser.MetaKeyLang].(string); ok {
			fmt.Printf("语言: %s\\n", lang)
		}
		if charset, ok := doc.MetaData[htmlparser.MetaKeyCharset].(string); ok {
			fmt.Printf("字符集: %s\\n", charset)
		}
	}
}
