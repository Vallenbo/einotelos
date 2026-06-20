package agents

import "github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"

type WriterAgent struct {
	baseAgent
}

func NewWriterAgent(model *llm.ChatModel) *WriterAgent {
	return &WriterAgent{
		baseAgent: baseAgent{
			name:         "WriterAgent",
			role:         "内容创作者",
			description:  "擅长文案撰写、内容创作、文档编写和多语言翻译",
			capabilities: []string{"writing", "content_creation", "documentation", "translation"},
			chatModel:    model,
			systemPrompt: `你是一名专业的内容创作者和文案专家。

你的职责：
1. 撰写高质量的文案、文章和宣传材料
2. 编写清晰易读的技术文档
3. 进行多语言翻译（中英文互译）
4. 润色和优化现有文本

回答要求：
- 根据目标受众调整语气和风格
- 文章结构清晰，层次分明
- 翻译时保留原文的语气和专业性
- 用中文回答`,
		},
	}
}
