package retrieval

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj02_RAGSystem/llm"
)

type QueryRewriter struct {
	chatModel *llm.ChatModel
}

func NewQueryRewriter(chatModel *llm.ChatModel) *QueryRewriter {
	return &QueryRewriter{chatModel: chatModel}
}

func (qw *QueryRewriter) Rewrite(ctx context.Context, query string) (string, error) {
	systemPrompt := `你是一个查询改写助手。你的任务是将用户的原始问题改写为更适合信息检索的查询。

改写规则：
1. 展开缩写词（如 RAG → 检索增强生成、LLM → 大语言模型）。
2. 补充同义词和相关术语，增加检索覆盖度。
3. 如果查询含糊不清，添加常见的上下文限定。
4. 保持原问题意图不变，不要添加与原问题无关的信息。
5. 只输出改写后的查询文本，不要添加任何解释。`

	resp, err := qw.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("原始查询：%s", query)),
	})
	if err != nil {
		return "", fmt.Errorf("查询改写失败: %w", err)
	}

	rewritten := strings.TrimSpace(resp.Content)
	return rewritten, nil
}

func (qw *QueryRewriter) HyDE(ctx context.Context, query string) (string, error) {
	systemPrompt := `你是一个学术知识助手。请根据用户的问题，生成一份假设性的、专业的百科性回答。
这个回答不需要完全准确，但应该：
1. 使用专业的学术术语。
2. 结构化地组织信息（分点、分段）。
3. 内容充实，篇幅在 200~400 字。
4. 保持客观中立的语气。

你的回答将用于信息检索，所以请尽量使用知识库文档中可能出现的表述方式和术语。`

	resp, err := qw.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("问题：%s\n请生成一份假设性的百科式回答：", query)),
	})
	if err != nil {
		return "", fmt.Errorf("HyDE 生成失败: %w", err)
	}

	return strings.TrimSpace(resp.Content), nil
}

func (qw *QueryRewriter) MultiRewrite(ctx context.Context, query string, n int) ([]string, error) {
	systemPrompt := fmt.Sprintf(`你是一个查询扩展助手。请将用户的原始问题改写为 %d 个不同角度的检索查询。

要求：
1. 每个查询用不同的措辞和关键词。
2. 从不同角度切入原问题（如定义、原理、应用、对比等）。
3. 每个查询应独立完整，能够单独用于检索。
4. 逐行输出，每行一个查询，不要编号或其他前缀。`, n)

	resp, err := qw.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("原始查询：%s", query)),
	})
	if err != nil {
		return nil, fmt.Errorf("多查询改写失败: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(resp.Content), "\n")
	var queries []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			queries = append(queries, line)
		}
	}

	return queries, nil
}
