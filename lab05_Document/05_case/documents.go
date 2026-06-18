package main

// 文档加载、解析与分割综合示例
// 完整演示了 RAG 文档处理流水线的三个核心步骤：
// 1. FileLoader 从本地加载文件（根据扩展名自动选择解析器）
// 2. 可选的二次解析（如自定义 Selector 过滤 HTML）
// 3. RecursiveSplitter 分割长文档为适合 embedding 和检索的块
// 本示例说明 Loader 内部已集成 Parser，多数场景下无需重复解析。
import (
	"context"
	"fmt"
	"log"

	fileloader "github.com/cloudwego/eino-ext/components/document/loader/file"
	htmlparser "github.com/cloudwego/eino-ext/components/document/parser/html"
	"github.com/cloudwego/eino-ext/components/document/transformer/splitter/recursive"
	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// 不指定 Parser 时 FileLoader 内部使用 ExtParser 根据文件扩展名自动选择解析器
	fileLoader, err := fileloader.NewFileLoader(ctx, &fileloader.FileLoaderConfig{})
	if err != nil {
		log.Fatalf("创建文件加载器失败: %v", err)
	}

	docs, err := fileLoader.Load(ctx, document.Source{
		URI: "./testdata/article.html",
	})
	if err != nil {
		log.Fatalf("加载文档失败: %v", err)
	}
	fmt.Printf("加载了 %d 个文档\\n", len(docs))

	// FileLoader 已自动解析 HTML，这里的 htmlParser 仅用于演示自定义解析场景
	// 当需要只提取 <body> 而排除导航/页脚时，可用此 Parser 二次处理
	htmlParser, err := htmlparser.NewParser(ctx, &htmlparser.Config{
		Selector: &htmlparser.BodySelector,
	})
	if err != nil {
		log.Fatalf("创建 HTML 解析器失败: %v", err)
	}

	parsedDocs := docs
	fmt.Printf("解析后得到 %d 个文档\\n", len(parsedDocs))
	_ = htmlParser

	// ChunkSize=500 是经验和模型输入限制的折中：块太小失去上下文，块太大浪费 token
	splitter, err := recursive.NewSplitter(ctx, &recursive.Config{
		ChunkSize:   500,
		OverlapSize: 50,
		Separators:  []string{"\\n", ".", "?", "!"},
		KeepType:    recursive.KeepTypeNone,
	})
	if err != nil {
		log.Fatalf("创建分割器失败: %v", err)
	}

	// 对每个解析后的文档逐一分割，合并结果为扁平的分块列表
	var allChunks []*schema.Document
	for _, doc := range parsedDocs {
		chunks, err := splitter.Transform(ctx, []*schema.Document{doc})
		if err != nil {
			log.Printf("分割文档失败: %v", err)
			continue
		}
		allChunks = append(allChunks, chunks...)
	}
	fmt.Printf("分割后得到 %d 个文档块\\n\\n", len(allChunks))

	for i, chunk := range allChunks {
		fmt.Printf("=== 块 %d ===\\n", i+1)
		fmt.Printf("内容长度: %d 字符\\n", len(chunk.Content))
		fmt.Printf("内容预览: %s...\\n", chunk.Content[:min(100, len(chunk.Content))])
		fmt.Printf("元数据: %v\\n\\n", chunk.MetaData)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
