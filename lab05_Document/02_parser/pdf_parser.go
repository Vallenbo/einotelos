package main

// PDF 解析器演示：从 PDF 二进制文件中提取文本内容为 schema.Document。
// PDF 是二进制格式，不能像文本文件一样直接读取，必须依赖专用解析库（如 unidoc/pdftotext）。
// ToPages 控制是否按页拆分：按页拆分便于精细检索，合并则方便全文语义理解。

import (
	"context"
	"fmt"
	"log"
	"os"

	pdfparser "github.com/cloudwego/eino-ext/components/document/parser/pdf"
	"github.com/cloudwego/eino/components/document/parser"
)

func main() {
	ctx := context.Background()

	// NewPDFParser（而非 NewParser）是 eino-ext 提供的 PDF 专用构造函数
	// ToPages=false：将所有页面合并为一个 Document，避免跨页上下文被割裂
	pdfParser, err := pdfparser.NewPDFParser(ctx, &pdfparser.Config{
		ToPages: false,
	})
	if err != nil {
		log.Fatalf("创建 PDF 解析器失败: %v", err)
	}

	file, err := os.Open("./testdata/sample.pdf")
	if err != nil {
		log.Fatalf("打开文件失败: %v\\n提示：请确保 ./testdata/sample.pdf 文件存在", err)
	}
	defer file.Close()

	// 运行时可通过 pdfparser.WithToPages(true) 覆盖配置，适合某些文档按页处理、某些合并的场景
	docs, err := pdfParser.Parse(ctx, file,
		parser.WithURI("./testdata/sample.pdf"),
	)
	if err != nil {
		log.Fatalf("解析 PDF 失败: %v", err)
	}

	fmt.Printf("解析了 %d 个文档\\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("\\n=== 文档 %d ===\\n", i+1)
		fmt.Printf("内容长度: %d 字符\\n", len(doc.Content))
		if len(doc.Content) > 0 {
			previewLen := min(100, len(doc.Content))
			fmt.Printf("内容预览: %s...\\n", doc.Content[:previewLen])
		}
		fmt.Printf("元数据: %v\\n", doc.MetaData)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
