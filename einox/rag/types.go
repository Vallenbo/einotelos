package rag

import (
	"fmt"
	"strings"
)

// BuildContext 将检索到的文档拼接成 LLM 友好的上下文文本。
// 格式：每条文档标注序号和相似度分数，方便 LLM 判断信息可信度。
func BuildContext(docs []*Document) string {
	if len(docs) == 0 {
		return "（知识库未命中相关内容）"
	}

	var builder strings.Builder
	for i, doc := range docs {
		builder.WriteString(fmt.Sprintf("【参考资料 %d】(相关度: %.2f)\n", i+1, doc.Score))
		builder.WriteString(doc.Content)
		builder.WriteString("\n\n")
	}

	return builder.String()
}
