package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
)

type TaskDecomposer struct {
	chatModel *llm.ChatModel
}

func NewTaskDecomposer(model *llm.ChatModel) *TaskDecomposer {
	return &TaskDecomposer{chatModel: model}
}

func (d *TaskDecomposer) Decompose(ctx context.Context, task string) ([]string, error) {
	prompt := fmt.Sprintf(
		`请将以下复杂任务拆分为 2~4 个可以独立并行执行的子任务。

任务：%s

分解原则：
1. 每个子任务应该是独立的，尽量减少依赖
2. 子任务描述要具体、可执行
3. 子任务之间可以有信息关联，但执行顺序不应有硬性依赖

请严格按以下格式输出（每行一个子任务，以 "SUB:" 开头）：
SUB: 子任务1的描述
SUB: 子任务2的描述
SUB: 子任务3的描述
...`,
		task,
	)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的任务分解专家，擅长将复杂问题拆解为可执行的子任务。"),
		schema.UserMessage(prompt),
	}

	resp, err := d.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("任务分解 LLM 调用失败: %w", err)
	}

	lines := strings.Split(resp.Content, "\n")
	var subtasks []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SUB:") {
			sub := strings.TrimPrefix(line, "SUB:")
			sub = strings.TrimSpace(sub)
			if sub != "" {
				subtasks = append(subtasks, sub)
			}
		}
	}

	if len(subtasks) == 0 {
		return nil, fmt.Errorf("LLM 未生成有效的子任务，原始响应: %s", resp.Content)
	}

	return subtasks, nil
}
