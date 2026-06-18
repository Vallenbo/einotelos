package main

import (
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// PromptTemplates 聚合多场景的提示词模板，通过方法组织使模板定义集中可复用。
// 设计原因：将不同用途的模板放在同一个类型下，调用方只需一个实例即可访问所有模板。
type PromptTemplates struct{}

// Translator 翻译助手模板。sourceLang 和 targetLang 通过 Sprintf 注入 system prompt，
// 使同一套模板逻辑支持任意语言对，无需为每种语言写单独模板。
func (p *PromptTemplates) Translator(sourceLang, targetLang string) prompt.ChatTemplate {
	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(fmt.Sprintf(
			"你是一个专业的翻译助手。请将%s翻译成%s。\n"+
				"要求：\n"+
				"1. 保持原文的语气和风格\n"+
				"2. 确保翻译准确、流畅\n"+
				"3. 只返回翻译结果，不要添加解释",
			sourceLang, targetLang,
		)),
		schema.UserMessage("{text}"),
	)
}

// CodeReviewer 代码审查模板。language 参数注入到 system prompt 和专业回答格式中，
// 模型收到后会自动带入该语言的最佳实践和编码规范。
func (p *PromptTemplates) CodeReviewer(language string) prompt.ChatTemplate {
	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(fmt.Sprintf(
			"你是一个资深的%s开发专家。请审查以下代码，并提供：\n"+
				"1. 潜在的bug或问题\n"+
				"2. 性能优化建议\n"+
				"3. 代码风格改进建议\n"+
				"4. 安全性评估",
			language,
		)),
		schema.UserMessage("请审查以下代码：\n\n```{language}\n{code}\n```"),
	)
}

// TechInterviewer 技术面试官模板。position 和 level 双参数让模板能适配不同岗位和级别，
// 生成的 system prompt 会引导模型用合适的难度提问和评估。
func (p *PromptTemplates) TechInterviewer(position, level string) prompt.ChatTemplate {
	return prompt.FromMessages(
		schema.FString,
		schema.SystemMessage(fmt.Sprintf(
			"你是一位%s职位的面试官，针对%s级别的候选人。\n"+
				"请根据候选人的回答：\n"+
				"1. 评估答案的准确性和深度\n"+
				"2. 提出有针对性的追问\n"+
				"3. 给出建设性的反馈",
			position, level,
		)),
		schema.UserMessage("候选人回答：{answer}\n\n请评估并追问。"),
	)
}
