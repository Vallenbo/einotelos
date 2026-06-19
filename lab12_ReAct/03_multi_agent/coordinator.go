package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// CoordinatorAgent 负责将复杂任务分解为有序步骤，并协调各 Agent 执行。
type CoordinatorAgent struct {
	chatModel model.ToolCallingChatModel
	agents    map[string]Agent
}

func NewCoordinatorAgent(chatModel model.ToolCallingChatModel, agents map[string]Agent) *CoordinatorAgent {
	return &CoordinatorAgent{
		chatModel: chatModel,
		agents:    agents,
	}
}

func (a *CoordinatorAgent) CreatePlan(ctx context.Context, task string) (*ExecutionPlan, error) {
	agentList := ""
	for name, agent := range a.agents {
		agentList += fmt.Sprintf("- %s: %s\n", name, agent.Role())
	}

	prompt := fmt.Sprintf(`作为协调者，请为以下任务制定执行计划：

任务: %s

可用的 Agent:
%s

请按照以下格式输出执行计划：
Step 1: [步骤描述] - Agent: [agent_name]
Step 2: [步骤描述] - Agent: [agent_name] - Depends on: Step 1
...

确保步骤之间的依赖关系清晰，每个步骤分配给最合适的 Agent。`, task, agentList)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个任务协调专家，擅长分解任务并分配给合适的团队成员。"),
		schema.UserMessage(prompt),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	plan := a.parsePlan(response.Content)
	return plan, nil
}

func (a *CoordinatorAgent) parsePlan(planText string) *ExecutionPlan {
	plan := &ExecutionPlan{
		Steps: []ExecutionStep{},
	}

	lines := strings.Split(planText, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Step") {
			step := ExecutionStep{
				ID:          fmt.Sprintf("step_%d", len(plan.Steps)+1),
				Description: line,
				AgentName:   "planner",
			}

			if strings.Contains(line, "Agent:") {
				parts := strings.Split(line, "Agent:")
				if len(parts) > 1 {
					agentPart := strings.TrimSpace(parts[1])
					agentName := strings.Split(agentPart, " ")[0]
					agentName = strings.Trim(agentName, "[]")
					step.AgentName = agentName
				}
			}

			plan.Steps = append(plan.Steps, step)
		}
	}

	return plan
}

func (a *CoordinatorAgent) SummarizeResults(ctx context.Context, task string, results map[string]string) string {
	summary := fmt.Sprintf("任务: %s\n\n", task)
	for id, result := range results {
		summary += fmt.Sprintf("%s:\n%s\n\n", id, result)
	}
	return summary
}
