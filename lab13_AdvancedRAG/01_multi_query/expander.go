package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// expandQueries 调用 LLM 将用户问题扩展为多个语义不同的子查询。
// num 控制扩展数量：过少覆盖不足，过多引入噪音。
// 设计思路：让 LLM 从不同角度（如：通俗表述、专业表述、子问题分解）重述用户 query。
func expandQueries(ctx context.Context, cm model.ToolCallingChatModel, query string, num int) ([]string, error) {
	prompt := fmt.Sprintf(`你是一个检索专家。请将用户的问题扩展为 %d 个语义不同的搜索查询。
要求：
1. 每个查询从不同角度表述同一信息需求
2. 部分查询使用同义词或更专业的术语
3. 部分查询将复杂问题分解为子问题
4. 直接输出查询，每行一个，不要编号

用户问题: %s`, num, query)

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是一个精准的查询扩展助手。"),
		schema.UserMessage(prompt),
	})
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(resp.Content), "\n")
	queries := make([]string, 0, num)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			queries = append(queries, line)
		}
	}
	if len(queries) == 0 {
		queries = append(queries, query)
	}
	return queries, nil
}

// generateHypothetical 生成"假设性文档"——如果存在一篇完美回答该问题的文档，它应该长什么样。
// HyDE 的核心洞察：文档空间的语义结构比 query 空间更稠密，用假设文档去检索比用 query 更稳定。
func generateHypothetical(ctx context.Context, cm model.ToolCallingChatModel, query string) (string, error) {
	prompt := fmt.Sprintf(`请根据以下问题，撰写一段假设性的知识库文档内容。
这段内容应该像一篇真实的百科或教程文章一样，直接包含回答该问题所需的完整信息。
不要提及"假设"或"虚拟"，直接写得像真实存在的知识文档。

问题: %s`, query)

	resp, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你擅长撰写知识库文档。"),
		schema.UserMessage(prompt),
	})
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}
