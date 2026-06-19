package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// WorkingMemoryAgent 通过一个 map 跟踪多步骤任务的中间结果。
type WorkingMemoryAgent struct {
	chatModel     model.ToolCallingChatModel
	workingMemory map[string]interface{}
	messages      []*schema.Message
}

func NewWorkingMemoryAgent(chatModel model.ToolCallingChatModel) *WorkingMemoryAgent {
	return &WorkingMemoryAgent{
		chatModel:     chatModel,
		workingMemory: make(map[string]interface{}),
		messages: []*schema.Message{
			schema.SystemMessage("你是一个助手，能够记住任务执行过程中的中间结果。"),
		},
	}
}

func (a *WorkingMemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	memoryContext := "\n当前工作记忆:\n"
	for key, value := range a.workingMemory {
		memoryContext += fmt.Sprintf("- %s: %v\n", key, value)
	}

	a.messages = append(a.messages, schema.UserMessage(userInput+memoryContext))

	response, err := a.chatModel.Generate(ctx, a.messages)
	if err != nil {
		return "", err
	}

	a.messages = append(a.messages, response)
	a.workingMemory[fmt.Sprintf("step_%d", len(a.workingMemory)+1)] = response.Content

	fmt.Printf("Agent: %s\n", response.Content)
	return response.Content, nil
}

// MemoryEntry 定义了单条记忆的标准结构。
type MemoryEntry struct {
	Timestamp time.Time
	Content   string
	Type      string // "conversation", "fact", "task"
	Metadata  map[string]interface{}
}

// demonstrateWorkingMemory 演示 Agent 在任务执行过程中如何维护中间状态。
func demonstrateWorkingMemory(ctx context.Context, chatModel model.ToolCallingChatModel) {
	agent := NewWorkingMemoryAgent(chatModel)

	fmt.Println("\n任务: 计算 (10 + 5) * 3 - 8")

	agent.Chat(ctx, "第一步：计算 10 + 5")
	agent.Chat(ctx, "第二步：将结果乘以 3")
	agent.Chat(ctx, "第三步：减去 8")
	agent.Chat(ctx, "最终结果是多少？")
}
