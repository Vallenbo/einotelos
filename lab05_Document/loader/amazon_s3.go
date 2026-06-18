package main

// Amazon S3 加载器演示：从 AWS S3 存储桶中读取文件并解析为 Document。
// 企业级文档通常存储在云对象存储而非本地，S3 Loader 支持 s3:// 协议 URI，
// 集成 AWS SDK 自动处理认证和下载。未指定凭证时使用默认凭证链（环境变量 ~/.aws/credentials）。

import (
	"context"
	"fmt"
	"log"

	s3loader "github.com/cloudwego/eino-ext/components/document/loader/s3"
	"github.com/cloudwego/eino/components/document"
)

func main() {
	ctx := context.Background()

	// Region 为 *string 指针类型，传 nil 或空指针时使用 AWS SDK 默认区域（从环境或配置文件读取）
	// 显式提供 Region 可避免多区域 bucket 访问时的路由错误
	region := "us-east-1"
	loader, err := s3loader.NewS3Loader(ctx, &s3loader.LoaderConfig{
		Region: &region,
	})
	if err != nil {
		log.Fatalf("创建加载器失败: %v", err)
	}

	// URI 格式固定为 s3://<bucket>/<key>，Loader 解析后调用 S3 GetObject API
	// 如果文件需要特定解析器（如 PDF），Loader 会根据扩展名自动选择
	docs, err := loader.Load(ctx, document.Source{
		URI: "s3://my-bucket/documents/article.pdf",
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
