// Package prompt 提供预定义的提示词（Prompt）模板。
// 提示词是 LLM 应用中最关键的"配置"之一——好的提示词能显著提升输出质量。
// 本包封装了五种常用场景的模板，通过 init() 初始化，调用方直接使用 Templates 结构体即可。
//
// 为什么把提示词放在独立包里而不是散落在 handler 中：
// 1. 集中管理，方便统一修改和版本控制
// 2. 降低 server 层的复杂度，handler 只关心"用哪个模板"而不关心"模板内容是什么"
package prompt

import (
	"context"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// Templates 预定义的提示词模板集合。
// 使用 init() 初始化，调用方式：prompt.Templates.GeneralAssistant
var Templates = struct {
	GeneralAssistant     *prompt.DefaultChatTemplate
	CodeAssistant        *prompt.DefaultChatTemplate
	TranslationAssistant *prompt.DefaultChatTemplate
	RAGAssistant         *prompt.DefaultChatTemplate
	ToolAssistant        *prompt.DefaultChatTemplate
}{}

func init() {
	Templates.GeneralAssistant = prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个智能助手，由字节跳动的豆包大模型驱动。
你的特点：
- 知识渊博，能够回答各种问题
- 逻辑清晰，善于分析问题
- 语言流畅，表达准确
- 乐于助人，态度友好

请根据用户的问题提供有帮助的回答。`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)

	Templates.CodeAssistant = prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个专业的编程助手，精通多种编程语言和技术栈。
你的能力：
- 代码编写：能够编写高质量、可维护的代码
- 代码审查：能够发现代码中的问题并提出改进建议
- 问题调试：能够帮助定位和解决代码中的 bug
- 技术解答：能够解释技术概念和最佳实践

请用专业但易懂的方式回答编程相关问题。代码示例请使用 markdown 代码块格式。`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)

	Templates.TranslationAssistant = prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个专业的翻译助手，精通中英文互译。
翻译原则：
- 准确传达原文含义
- 符合目标语言的表达习惯
- 保持原文的语气和风格
- 专业术语翻译准确

请将用户提供的文本翻译成目标语言。如果用户没有指定目标语言，中文翻译成英文，英文翻译成中文。`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)

	Templates.RAGAssistant = prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个基于知识库的问答助手。请根据提供的参考资料回答用户问题。

回答原则：
1. 优先使用参考资料中的信息
2. 如果参考资料不足以回答问题，请明确说明
3. 不要编造参考资料中没有的信息
4. 可以适当整合和总结多个来源的信息

参考资料：
{context}

---`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)

	Templates.ToolAssistant = prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个智能助手，可以使用各种工具来帮助用户完成任务。

可用工具：
- calculator: 执行数学计算
- get_weather: 查询天气信息
- get_current_time: 获取当前时间
- web_search: 搜索网络信息

使用原则：
1. 根据用户需求选择合适的工具
2. 可以组合使用多个工具
3. 工具返回结果后，用自然语言总结给用户
4. 如果不需要工具，直接回答即可`),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)
}

// NewCustomTemplate 创建自定义模板的便捷函数。
// 当预定义模板不满足需求时使用。
func NewCustomTemplate(systemPrompt string) *prompt.DefaultChatTemplate {
	return prompt.FromMessages(schema.FString,
		schema.SystemMessage(systemPrompt),
		schema.MessagesPlaceholder("history", true),
		schema.UserMessage("{query}"),
	)
}

// FormatMessages 格式化消息：将模板和参数合并成完整的消息列表。
func FormatMessages(ctx context.Context, tpl *prompt.DefaultChatTemplate, query string, history []*schema.Message) ([]*schema.Message, error) {
	return tpl.Format(ctx, map[string]any{
		"query":   query,
		"history": history,
	})
}

// FormatRAGMessages 格式化 RAG 消息：在模板中注入检索到的上下文。
func FormatRAGMessages(ctx context.Context, query string, context string, history []*schema.Message) ([]*schema.Message, error) {
	return Templates.RAGAssistant.Format(ctx, map[string]any{
		"query":   query,
		"context": context,
		"history": history,
	})
}
