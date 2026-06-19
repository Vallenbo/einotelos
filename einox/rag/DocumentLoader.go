package rag

import (
	"context"
)

// DocumentLoader 文档加载器接口。
// 从不同来源（文本、文件、URL）加载原始文档。
// 定义为接口便于扩展新的加载方式。
type DocumentLoader interface {
	Load(ctx context.Context, source string) ([]*Document, error)
}

// TextLoader 最简单的加载器：直接将输入文本作为一个文档。
// 适合从用户输入或简单字符串创建文档的场景。
type TextLoader struct{}

func (l *TextLoader) Load(ctx context.Context, source string) ([]*Document, error) {
	doc := &Document{
		ID:      generateID(source),
		Content: source,
		MetaData: map[string]any{
			"source": "text",
		},
	}
	return []*Document{doc}, nil
}
