package main

import (
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"
)

// BuildContext 将检索结果拼接为结构化的证据文本，方便模型理解每段内容的来源。
// 保留文档 ID 是为了支持后续的溯源验证，让调用方能追溯到原始知识条目。
func BuildContext(docs []*schema.Document) string {
	if len(docs) == 0 {
		return ""
	}
	var b strings.Builder
	for i, d := range docs {
		// 除文档 ID 外，还可在此处嵌入来源、相关性分数、chunk_id 等元信息。
		// 这些信息不影响模型回答，但对调试和可信度审计非常关键。
		fmt.Fprintf(&b, "证据%d（id=%s）:\n%s\n\n", i+1, d.ID, d.Content)
	}
	return b.String()
}
