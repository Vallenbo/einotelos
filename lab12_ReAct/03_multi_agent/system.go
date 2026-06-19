package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
)

// Agent 定义了所有智能体的统一接口。
type Agent interface {
	Name() string
	Role() string
	Process(ctx context.Context, input string) (string, error)
}

// MultiAgentSystem 是协调框架，管理所有 Agent 实例和协调者。
type MultiAgentSystem struct {
	chatModel   model.ToolCallingChatModel
	agents      map[string]Agent
	coordinator *CoordinatorAgent
}

func NewMultiAgentSystem(chatModel model.ToolCallingChatModel) *MultiAgentSystem {
	system := &MultiAgentSystem{
		chatModel: chatModel,
		agents:    make(map[string]Agent),
	}

	system.agents["planner"] = NewPlannerAgent(chatModel)
	system.agents["researcher"] = NewResearcherAgent(chatModel)
	system.agents["writer"] = NewWriterAgent(chatModel)
	system.agents["reviewer"] = NewReviewerAgent(chatModel)
	system.agents["developer"] = NewDeveloperAgent(chatModel)

	system.coordinator = NewCoordinatorAgent(chatModel, system.agents)

	return system
}

func (s *MultiAgentSystem) ExecuteTask(ctx context.Context, task string) (string, error) {
	fmt.Printf("\n收到任务: %s\n", task)
	fmt.Println("协调者正在分析任务...")

	plan, err := s.coordinator.CreatePlan(ctx, task)
	if err != nil {
		return "", fmt.Errorf("创建计划失败: %w", err)
	}

	fmt.Printf("\n执行计划:\n%s\n", plan)

	results := make(map[string]string)
	for _, step := range plan.Steps {
		fmt.Printf("\n--- 执行步骤: %s (负责人: %s) ---\n", step.Description, step.AgentName)

		agent, exists := s.agents[step.AgentName]
		if !exists {
			return "", fmt.Errorf("未找到 Agent: %s", step.AgentName)
		}

		input := step.Description
		if step.DependsOn != "" {
			if prevResult, ok := results[step.DependsOn]; ok {
				input = fmt.Sprintf("%s\n\n前置步骤结果:\n%s", input, prevResult)
			}
		}

		result, err := agent.Process(ctx, input)
		if err != nil {
			return "", fmt.Errorf("Agent %s 处理失败: %w", agent.Name(), err)
		}

		results[step.ID] = result
		fmt.Printf("\n%s 完成工作:\n%s\n", agent.Name(), result)
	}

	finalResult := s.coordinator.SummarizeResults(ctx, task, results)
	return finalResult, nil
}

// ExecutionPlan 包含一个有序的执行步骤列表。
type ExecutionPlan struct {
	Steps []ExecutionStep
}

// ExecutionStep 定义单步任务。
type ExecutionStep struct {
	ID          string
	Description string
	AgentName   string
	DependsOn   string
}
