package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// MemoryAgent 通过消息列表实现短期记忆，是所有记忆类型的基础。
type MemoryAgent struct {
	chatModel           model.ToolCallingChatModel
	conversationHistory []*schema.Message
	maxHistory          int
}

// NewMemoryAgent 初始化系统消息作为对话起点。
func NewMemoryAgent(chatModel model.ToolCallingChatModel, maxHistory int) *MemoryAgent {
	return &MemoryAgent{
		chatModel: chatModel,
		conversationHistory: []*schema.Message{
			schema.SystemMessage("你是一个有记忆的助手，能够记住之前的对话内容。"),
		},
		maxHistory: maxHistory,
	}
}

// Chat 将用户输入追加到对话历史、调用模型、并将回复追加回历史。
func (a *MemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	a.conversationHistory = append(a.conversationHistory, schema.UserMessage(userInput))

	if len(a.conversationHistory) > a.maxHistory+1 {
		a.conversationHistory = append(
			a.conversationHistory[:1],
			a.conversationHistory[len(a.conversationHistory)-a.maxHistory:]...,
		)
	}

	response, err := a.chatModel.Generate(ctx, a.conversationHistory)
	if err != nil {
		return "", err
	}

	a.conversationHistory = append(a.conversationHistory, response)
	return response.Content, nil
}

// demonstrateShortTermMemory 通过连续的对话展示短期记忆的效果。
func demonstrateShortTermMemory(ctx context.Context, chatModel model.ToolCallingChatModel) {
	agent := NewMemoryAgent(chatModel, 10)

	conversations := []string{
		"你好，我叫张三。",
		"我喜欢打篮球。",
		"我的生日是 5 月 20 日。",
		"我最喜欢的球队是湖人队。",
		"请告诉我，我叫什么名字？",
		"我喜欢什么运动？",
		"我的生日是什么时候？",
	}

	for i, userInput := range conversations {
		fmt.Printf("\n轮次 %d:\n", i+1)
		fmt.Printf("用户: %s\n", userInput)

		response, err := agent.Chat(ctx, userInput)
		if err != nil {
			log.Printf("对话失败: %v", err)
			continue
		}

		fmt.Printf("Agent: %s\n", response)
	}
}
