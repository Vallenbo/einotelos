package main

// 扩展解析器（ExtParser）演示：根据文件扩展名自动路由到对应解析器。
// 生产环境的文档库通常包含多种格式（HTML、PDF、Markdown 等），
// ExtParser 通过扩展名映射避免了手动判断格式的繁琐，同时支持 FallbackParser
// 处理未注册的类型（默认回退到 TextParser）。

import (
	"context"
	"fmt"
	"log"
	"os"

	htmlparser "github.com/cloudwego/eino-ext/components/document/parser/html"
	pdfparser "github.com/cloudwego/eino-ext/components/document/parser/pdf"
	"github.com/cloudwego/eino/components/document/parser"
)

func main() {
	ctx := context.Background()

	// HTML 和 PDF 解析器使用不同的构造函数（NewParser vs NewPDFParser），
	// 这是 eino-ext 各组件 API 风格不统一的体现，使用时需查阅对应文档
	htmlParser, err := htmlparser.NewParser(ctx, &htmlparser.Config{})
	if err != nil {
		log.Fatalf("创建 HTML 解析器失败: %v", err)
	}

	pdfParser, err := pdfparser.NewPDFParser(ctx, &pdfparser.Config{
		ToPages: false,
	})
	if err != nil {
		log.Fatalf("创建 PDF 解析器失败: %v", err)
	}

	// 注册映射：键为扩展名（含点），值为对应解析器实例
	// 未注册的扩展名（如 .txt）自动使用默认的 TextParser 回退
	extParser, err := parser.NewExtParser(ctx, &parser.ExtParserConfig{
		Parsers: map[string]parser.Parser{
			".html": htmlParser,
			".htm":  htmlParser,
			".pdf":  pdfParser,
		},
	})
	if err != nil {
		log.Fatalf("创建扩展解析器失败: %v", err)
	}

	// 故意包含 .txt 文件，观察 FallbackParser 的自动降级行为
	files := []string{
		"./testdata/sample.html",
		"./testdata/sample.pdf",
		"./testdata/sample.txt",
	}

	for _, filePath := range files {
		file, err := os.Open(filePath)
		if err != nil {
			log.Printf("打开文件失败 %s: %v", filePath, err)
			continue
		}

		// WithURI 是必需的：ExtParser 从 URI 中提取扩展名来决定使用哪个 Parser
		docs, err := extParser.Parse(ctx, file, parser.WithURI(filePath))
		file.Close()

		if err != nil {
			log.Printf("解析文件失败 %s: %v", filePath, err)
			continue
		}

		fmt.Printf("\\n文件: %s\\n", filePath)
		fmt.Printf("解析了 %d 个文档\\n", len(docs))
		for i, doc := range docs {
			fmt.Printf("  文档 %d: 长度 %d 字符\\n", i+1, len(doc.Content))
		}
	}
}
