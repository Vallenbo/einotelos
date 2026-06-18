package main

// URL 加载器演示：从 Web 页面（HTTP/HTTPS）获取内容并解析为 Document。
// 网络内容加载是 RAG 流水线中常见的数据源之一，适合抓取在线文档、博客等。
// URL Loader 内部默认使用 HTML Parser，自动处理下载和正文提取。

import (
	"context"
	"fmt"
	"log"
	"testing"

	urlloader "github.com/cloudwego/eino-ext/components/document/loader/url"
	"github.com/cloudwego/eino/components/document"
)

// main02 避免与同目录下其他 main 冲突
func Test_main02(t *testing.T) {
	ctx := context.Background()

	loader, err := urlloader.NewLoader(ctx, &urlloader.LoaderConfig{})
	if err != nil {
		log.Fatalf("创建加载器失败: %v", err)
	}

	// Source.URI 是 URL 时，Loader 会发起 HTTP GET 请求，再通过内置解析器提取文本
	docs, err := loader.Load(ctx, document.Source{
		URI: "https://example.com",
	})
	if err != nil {
		log.Fatalf("加载文档失败: %v", err)
	}

	fmt.Printf("加载了 %d 个文档\\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("\\n=== 文档 %d ===\\n", i+1)
		content := doc.Content
		if len(content) > 200 {
			content = content[:200] + "..."
		}
		fmt.Printf("内容预览: %s\\n", content)
		fmt.Printf("内容长度: %d 字符\\n", len(doc.Content))
		fmt.Printf("元数据: %v\\n", doc.MetaData)
	}
}
