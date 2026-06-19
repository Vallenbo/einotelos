package rag

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/cloudwego/eino/schema"
)

// Document RAG 流程中的核心数据单元。
// 包含原始内容、向量表示、相似度分数和元数据。
// ID 通过对内容哈希生成，确保相同内容的文档有相同 ID（天然去重）。
type Document struct {
	ID       string
	Content  string
	MetaData map[string]any
	Vector   []float64
	Score    float64
}

// ToSchemaDocument 转为 Eino 的 schema.Document。
// 在需要与 Eino 内置组件交互时使用。
func (d *Document) ToSchemaDocument() *schema.Document {
	return &schema.Document{
		ID:       d.ID,
		Content:  d.Content,
		MetaData: d.MetaData,
	}
}

// FromSchemaDocument 从 Eino 的 schema.Document 转换。
func FromSchemaDocument(doc *schema.Document) *Document {
	return &Document{
		ID:       doc.ID,
		Content:  doc.Content,
		MetaData: doc.MetaData,
	}
}

// generateID 通过对内容做 SHA-256 哈希取前 8 字节生成文档 ID。
// 相同的文本会生成相同的 ID，天然支持去重。
func generateID(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:8])
}
