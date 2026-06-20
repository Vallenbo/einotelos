package agents

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
)

type Agent interface {
	Name() string
	Role() string
	Description() string
	Capabilities() []string
	Process(ctx context.Context, task string) (string, error)
}

type baseAgent struct {
	name         string
	role         string
	description  string
	capabilities []string
	systemPrompt string
	chatModel    *llm.ChatModel
}

func (a *baseAgent) Name() string           { return a.name }
func (a *baseAgent) Role() string           { return a.role }
func (a *baseAgent) Description() string    { return a.description }
func (a *baseAgent) Capabilities() []string { return a.capabilities }

func (a *baseAgent) Process(ctx context.Context, task string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage(a.systemPrompt),
		schema.UserMessage(task),
	}

	resp, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("Agent [%s] 处理任务失败: %w", a.name, err)
	}

	return resp.Content, nil
}
