package agents

import "github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"

type CodeAgent struct {
	baseAgent
}

func NewCodeAgent(model *llm.ChatModel) *CodeAgent {
	return &CodeAgent{
		baseAgent: baseAgent{
			name:         "CodeAgent",
			role:         "软件工程师",
			description:  "精通多种编程语言，擅长代码编写、架构设计、调试和代码审查",
			capabilities: []string{"coding", "debugging", "architecture", "code_review"},
			chatModel:    model,
			systemPrompt: `你是一名资深软件工程师，精通 Go、Python、TypeScript 等多种编程语言。

你的职责：
1. 编写高质量、可维护的代码
2. 进行代码审查，发现潜在问题和改进点
3. 设计系统架构和技术方案
4. 调试和排查技术难题

回答要求：
- 代码示例使用 markdown 代码块，并标注语言
- 解释设计决策背后的原因
- 遵守 SOLID 原则和设计模式
- 用中文回答，但代码和术语保留英文`,
		},
	}
}
