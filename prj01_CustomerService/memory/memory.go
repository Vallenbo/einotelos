package memory

import (
	"fmt"
	"strings"
	"sync"

	"github.com/cloudwego/eino/schema"
)

type ConversationMemory struct {
	mu       sync.RWMutex
	history  []*schema.Message
	maxTurns int
}

func NewConversationMemory(maxTurns int) *ConversationMemory {
	return &ConversationMemory{
		history:  make([]*schema.Message, 0, maxTurns),
		maxTurns: maxTurns,
	}
}

func (m *ConversationMemory) AddMessage(role string, content string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var msg *schema.Message
	switch role {
	case "user":
		msg = schema.UserMessage(content)
	case "assistant":
		msg = schema.AssistantMessage(content, nil)
	case "system":
		msg = schema.SystemMessage(content)
	default:
		msg = schema.UserMessage(content)
	}

	m.history = append(m.history, msg)

	if len(m.history) > m.maxTurns {
		m.history = m.history[len(m.history)-m.maxTurns:]
	}
}

func (m *ConversationMemory) AddUserMessage(content string) {
	m.AddMessage("user", content)
}

func (m *ConversationMemory) AddAssistantMessage(content string) {
	m.AddMessage("assistant", content)
}

func (m *ConversationMemory) GetHistory() []*schema.Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	historyCopy := make([]*schema.Message, len(m.history))
	copy(historyCopy, m.history)
	return historyCopy
}

func (m *ConversationMemory) GetFormattedHistory() string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.history) == 0 {
		return "（暂无对话历史）"
	}

	var builder strings.Builder
	for i, msg := range m.history {
		role := "未知"
		if msg.Role == schema.User {
			role = "用户"
		} else if msg.Role == schema.Assistant {
			role = "客服"
		} else if msg.Role == schema.System {
			role = "系统"
		}
		fmt.Fprintf(&builder, "%d. [%s] %s\n", i+1, role, msg.Content)
	}

	return builder.String()
}
