package workflow

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj01_CustomerService/intent"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/knowledge"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/llm"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/memory"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/tools"
)

type CustomerService struct {
	ChatModel        *llm.ChatModel
	FAQModule        *knowledge.FAQModule
	OrderTool        *tools.OrderQueryTool
	TicketTool       *tools.TicketTool
	Memory           *memory.ConversationMemory
	IntentClassifier *intent.IntentClassifier
}

type CustomerServiceConfig struct {
	ChatModel        *llm.ChatModel
	FAQModule        *knowledge.FAQModule
	OrderTool        *tools.OrderQueryTool
	TicketTool       *tools.TicketTool
	Memory           *memory.ConversationMemory
	IntentClassifier *intent.IntentClassifier
}

func NewCustomerService(cfg *CustomerServiceConfig) *CustomerService {
	return &CustomerService{
		ChatModel:        cfg.ChatModel,
		FAQModule:        cfg.FAQModule,
		OrderTool:        cfg.OrderTool,
		TicketTool:       cfg.TicketTool,
		Memory:           cfg.Memory,
		IntentClassifier: cfg.IntentClassifier,
	}
}

func (s *CustomerService) HandleOrderQuery(ctx context.Context, query string) (string, error) {
	sysPrompt := "你是一个助手，负责从用户输入中提取订单号。请以 JSON 格式返回: {\"order_id\": \"xxx\"}。只返回 JSON，不要其他内容。"
	result, err := s.ChatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(sysPrompt),
		schema.UserMessage(query),
	})
	if err != nil {
		return "", fmt.Errorf("LLM 生成失败: %w", err)
	}

	return s.OrderTool.InvokableRun(ctx, result.Content)
}

func (s *CustomerService) HandleCreateTicket(ctx context.Context, query string) (string, error) {
	sysPrompt := "你是一个工单创建助手。请从用户输入中提取工单信息，以 JSON 格式返回。\n工单参数：\n  - title (string): 工单标题，简要描述问题\n  - description (string): 问题详细描述\n  - priority (string): 优先级 low/medium/high\nJSON 格式: {\"title\": \"...\", \"description\": \"...\", \"priority\": \"low|medium|high\"}\n只返回 JSON，不要其他内容。"
	result, err := s.ChatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(sysPrompt),
		schema.UserMessage(query),
	})
	if err != nil {
		return "", fmt.Errorf("LLM 生成失败: %w", err)
	}

	return s.TicketTool.InvokableRun(ctx, result.Content)
}

func (s *CustomerService) HandleGeneral(ctx context.Context, query string, history []*schema.Message) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个友好、专业的电商客服助手。请用中文简洁回答用户的问题。如果用户的问题涉及订单、退货、投诉等，请引导用户提供具体的订单号或问题详情。"),
	}

	recentHistory := history
	if len(history) > 6 {
		recentHistory = history[len(history)-6:]
	}
	messages = append(messages, recentHistory...)
	messages = append(messages, schema.UserMessage(query))

	result, err := s.ChatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM 生成失败: %w", err)
	}

	return result.Content, nil
}

func (s *CustomerService) HandleFAQ(ctx context.Context, query string) (string, []*schema.Message, error) {
	ctxStr, docs, err := s.FAQModule.Search(ctx, query)
	if err != nil {
		return "", nil, fmt.Errorf("FAQ 检索失败: %w", err)
	}

	sysPrompt := fmt.Sprintf("你是一个电商客服助手。请根据以下参考知识回答用户的问题。\n\n参考知识：\n%s\n\n请用中文简洁、专业地回答。如果参考知识无法覆盖用户的问题，请如实告知并建议用户联系人工客服。", ctxStr)
	resp, err := s.ChatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(sysPrompt),
		schema.UserMessage(query),
	})
	if err != nil {
		return "", nil, fmt.Errorf("LLM 生成失败: %w", err)
	}

	_ = docs
	return resp.Content, nil, nil
}
