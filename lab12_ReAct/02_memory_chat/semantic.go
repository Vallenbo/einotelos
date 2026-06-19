package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// SemanticMemoryAgent 基于知识片段列表实现语义记忆。
type SemanticMemoryAgent struct {
	chatModel     model.ToolCallingChatModel
	knowledgeBase []string
}

func NewSemanticMemoryAgent(chatModel model.ToolCallingChatModel) *SemanticMemoryAgent {
	return &SemanticMemoryAgent{
		chatModel:     chatModel,
		knowledgeBase: []string{},
	}
}

func (a *SemanticMemoryAgent) AddKnowledge(ctx context.Context, knowledge string) {
	a.knowledgeBase = append(a.knowledgeBase, knowledge)
	fmt.Printf("已添加知识: %s\n", knowledge)
}

func (a *SemanticMemoryAgent) QueryWithMemory(ctx context.Context, query string) (string, error) {
	context := "相关知识:\n"
	for _, k := range a.knowledgeBase {
		context += fmt.Sprintf("- %s\n", k)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是一个知识助手，请基于提供的知识回答问题。"),
		schema.UserMessage(fmt.Sprintf("%s\n\n问题: %s", context, query)),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// demonstrateSemanticMemory 演示基于知识的语义记忆。
func demonstrateSemanticMemory(ctx context.Context, chatModel model.ToolCallingChatModel) {
	agent := NewSemanticMemoryAgent(chatModel)

	knowledge := []string{
		"Eino 是字节跳动开源的 LLM 应用开发框架。",
		"Go 是一种静态类型的编译型编程语言。",
		"RAG 是检索增强生成技术，结合了检索和生成。",
		"Agent 是能够自主决策和行动的智能体。",
		"向量数据库用于存储和检索高维向量数据。",
	}

	for _, k := range knowledge {
		agent.AddKnowledge(ctx, k)
	}

	queries := []string{
		"什么是 Eino？",
		"告诉我关于 RAG 的信息。",
		"Go 语言有什么特点？",
	}

	for _, query := range queries {
		fmt.Printf("\n查询: %s\n", query)
		response, _ := agent.QueryWithMemory(ctx, query)
		fmt.Printf("回答: %s\n", response)
	}
}
