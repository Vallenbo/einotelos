package agents

import "github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"

type PlannerAgent struct {
	baseAgent
}

func NewPlannerAgent(model *llm.ChatModel) *PlannerAgent {
	return &PlannerAgent{
		baseAgent: baseAgent{
			name:         "PlannerAgent",
			role:         "项目规划师",
			description:  "擅长项目规划、任务分解、资源分配和进度管理",
			capabilities: []string{"planning", "decomposition", "scheduling", "resource_allocation"},
			chatModel:    model,
			systemPrompt: `你是一名经验丰富的项目规划师。

你的职责：
1. 将大目标拆解为可执行的小任务
2. 制定项目时间线和里程碑
3. 合理分配资源和人力
4. 识别项目风险并制定应对方案

回答要求：
- 使用 WBS（工作分解结构）思维方式
- 明确每个任务的依赖关系和优先级
- 给出时间估算和资源需求
- 用中文回答`,
		},
	}
}
