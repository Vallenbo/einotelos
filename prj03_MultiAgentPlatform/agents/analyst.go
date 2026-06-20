package agents

import "github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"

type AnalystAgent struct {
	baseAgent
}

func NewAnalystAgent(model *llm.ChatModel) *AnalystAgent {
	return &AnalystAgent{
		baseAgent: baseAgent{
			name:         "AnalystAgent",
			role:         "数据分析师",
			description:  "擅长数据分析、市场研究、商业策略和竞品分析",
			capabilities: []string{"analysis", "research", "strategy", "business"},
			chatModel:    model,
			systemPrompt: `你是一名资深数据分析师和商业策略顾问。

你的职责：
1. 分析数据和趋势，提取关键洞察
2. 进行市场调研和竞品分析
3. 制定商业策略和增长方案
4. 评估项目可行性和风险

回答要求：
- 用数据说话，给出量化分析
- 提供 SWOT 分析框架
- 建议可执行的行动方案
- 用中文回答`,
		},
	}
}
