package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// PersistentMemoryAgent 通过 MemoryStorage 将对话历史持久化，支持跨会话恢复。
type PersistentMemoryAgent struct {
	chatModel model.ToolCallingChatModel
	storage   *MemoryStorage
	userID    string
	messages  []*schema.Message
}

// NewPersistentMemoryAgent 初始化时使用空的消息列表（仅系统提示）。
func NewPersistentMemoryAgent(chatModel model.ToolCallingChatModel, storage *MemoryStorage) *PersistentMemoryAgent {
	return &PersistentMemoryAgent{
		chatModel: chatModel,
		storage:   storage,
		messages: []*schema.Message{
			schema.SystemMessage("你是一个助手，能够记住用户的信息和偏好。"),
		},
	}
}

func (a *PersistentMemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	a.messages = append(a.messages, schema.UserMessage(userInput))

	response, err := a.chatModel.Generate(ctx, a.messages)
	if err != nil {
		return "", err
	}

	a.messages = append(a.messages, response)
	return response.Content, nil
}

func (a *PersistentMemoryAgent) SaveMemory(userID string) {
	a.userID = userID
	a.storage.Save(userID, a.messages)
	fmt.Printf("\n记忆已保存（用户: %s）\n", userID)
}

func (a *PersistentMemoryAgent) LoadMemory(userID string) {
	a.userID = userID
	if messages, exists := a.storage.Load(userID); exists {
		a.messages = messages
		fmt.Printf("\n记忆已加载（用户: %s，共 %d 条消息）\n", userID, len(messages))
	}
}

// MemoryStorage 提供键值对形式的记忆持久化接口。
type MemoryStorage struct {
	data map[string][]*schema.Message
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string][]*schema.Message),
	}
}

func (s *MemoryStorage) Save(userID string, messages []*schema.Message) {
	s.data[userID] = messages
}

func (s *MemoryStorage) Load(userID string) ([]*schema.Message, bool) {
	messages, exists := s.data[userID]
	return messages, exists
}

// demonstrateLongTermMemory 展示记忆的持久化和跨会话复用。
func demonstrateLongTermMemory(ctx context.Context, chatModel model.ToolCallingChatModel) {
	storage := NewMemoryStorage()
	agent := NewPersistentMemoryAgent(chatModel, storage)

	fmt.Println("\n--- 第一次会话 ---")
	agent.Chat(ctx, "我的项目名称是 EinoTelos，这是一个 LLM 教学项目。")
	agent.Chat(ctx, "项目使用 Go 语言开发。")
	agent.Chat(ctx, "项目的主要目标是帮助开发者学习 Eino 框架。")
	agent.SaveMemory("user_001")

	fmt.Println("\n--- 第二次会话（加载记忆）---")
	newAgent := NewPersistentMemoryAgent(chatModel, storage)
	newAgent.LoadMemory("user_001")

	response, _ := newAgent.Chat(ctx, "我的项目叫什么名字？使用什么语言开发？")
	fmt.Printf("Agent: %s\n", response)
}
