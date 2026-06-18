package main

// 本地文件加载器演示：从文件系统读取文件并解析为 Document。
// 本地加载是 RAG 管线的数据入口之一，FileLoader 根据文件扩展名自动选择解析器，
// 并将文件名、扩展名、源路径等上下文信息写入 MetaData，便于后续过滤和溯源。

import (
	"context"
	"fmt"
	"log"
	"testing"

	fileloader "github.com/cloudwego/eino-ext/components/document/loader/file"
	"github.com/cloudwego/eino/components/document"
)

// main01 避免与同目录下其他 main 冲突
func Test_main01(t *testing.T) {
	ctx := context.Background()

	// UseNameAsID 设为 true 时，Loader 自动以文件名为文档 ID，便于去重和引用
	loader, err := fileloader.NewFileLoader(ctx, &fileloader.FileLoaderConfig{})
	if err != nil {
		log.Fatalf("创建加载器失败: %v", err)
	}

	// URI 支持相对路径和绝对路径，Loader 会自动解析并读取文件内容
	docs, err := loader.Load(ctx, document.Source{
		URI: "./test.txt",
	})
	if err != nil {
		log.Fatalf("加载文档失败: %v", err)
	}

	fmt.Printf("加载了 %d 个文档\\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("\\n=== 文档 %d ===\\n", i+1)
		fmt.Printf("内容: %s\\n", doc.Content)
		fmt.Printf("元数据: %v\\n", doc.MetaData)

		// 元数据字段可用于检索过滤，例如只检索特定扩展名的文档
		if fileName, ok := doc.MetaData[fileloader.MetaKeyFileName].(string); ok {
			fmt.Printf("文件名: %s\\n", fileName)
		}
		if extension, ok := doc.MetaData[fileloader.MetaKeyExtension].(string); ok {
			fmt.Printf("扩展名: %s\\n", extension)
		}
		if source, ok := doc.MetaData[fileloader.MetaKeySource].(string); ok {
			fmt.Printf("源路径: %s\\n", source)
		}
	}
}
