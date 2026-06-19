package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// rewriteQuery 在无相关文档时改写 query，尝试从不同角度检索。
// 这是 Corrective RAG 的"纠正"步骤：不满足于检索失败，而是主动调整策略。
func rewriteQuery(ctx context.Context, cm model.ToolCallingChatModel, query string) string {
	prompt := fmt.Sprintf(`搜索结果为空, 请改写用户的问题, 使用不同的关键词和表达方式, 以便能搜到相关信息。
直接输出改写后的查询, 不要解释。

原问题: %s`, query)

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个查询改写助手。"),
		schema.UserMessage(prompt),
	})
	if err != nil {
		log.Printf("query 改写失败: %v", err)
		return query
	}
	return strings.TrimSpace(resp.Content)
}

// generateAnswer 用相关文档作为上下文生成最终回答。
func generateAnswer(ctx context.Context, cm model.ToolCallingChatModel, query string, contexts []string) string {
	context := strings.Join(contexts, "\n---\n")
	prompt := fmt.Sprintf(`基于以下知识库内容回答用户问题。
如果知识库内容不足以回答问题, 请诚实告知。

知识库内容:
%s

用户问题: %s`, context, query)

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个基于知识的问答助手。"),
		schema.UserMessage(prompt),
	})
	if err != nil {
		return fmt.Sprintf("生成回答失败: %v", err)
	}
	return resp.Content
}
