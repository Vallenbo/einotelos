package main

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// PlannerAgent 负责需求分析和任务规划。
type PlannerAgent struct {
	chatModel model.ToolCallingChatModel
}

func NewPlannerAgent(chatModel model.ToolCallingChatModel) *PlannerAgent {
	return &PlannerAgent{chatModel: chatModel}
}

func (a *PlannerAgent) Name() string { return "Planner" }
func (a *PlannerAgent) Role() string { return "负责任务规划和需求分析" }

func (a *PlannerAgent) Process(ctx context.Context, input string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的项目规划师，擅长分析需求和制定详细计划。"),
		schema.UserMessage(input),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// ResearcherAgent 负责信息收集和调研。
type ResearcherAgent struct {
	chatModel model.ToolCallingChatModel
}

func NewResearcherAgent(chatModel model.ToolCallingChatModel) *ResearcherAgent {
	return &ResearcherAgent{chatModel: chatModel}
}

func (a *ResearcherAgent) Name() string { return "Researcher" }
func (a *ResearcherAgent) Role() string { return "负责信息收集和研究分析" }

func (a *ResearcherAgent) Process(ctx context.Context, input string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的研究员，擅长收集信息、分析数据和提供深入见解。"),
		schema.UserMessage(input),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// WriterAgent 负责文案和文档创作。
type WriterAgent struct {
	chatModel model.ToolCallingChatModel
}

func NewWriterAgent(chatModel model.ToolCallingChatModel) *WriterAgent {
	return &WriterAgent{chatModel: chatModel}
}

func (a *WriterAgent) Name() string { return "Writer" }
func (a *WriterAgent) Role() string { return "负责内容创作和文档编写" }

func (a *WriterAgent) Process(ctx context.Context, input string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的内容创作者，擅长撰写清晰、吸引人的文案和文档。"),
		schema.UserMessage(input),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// ReviewerAgent 负责质量审查。
type ReviewerAgent struct {
	chatModel model.ToolCallingChatModel
}

func NewReviewerAgent(chatModel model.ToolCallingChatModel) *ReviewerAgent {
	return &ReviewerAgent{chatModel: chatModel}
}

func (a *ReviewerAgent) Name() string { return "Reviewer" }
func (a *ReviewerAgent) Role() string { return "负责质量审查和改进建议" }

func (a *ReviewerAgent) Process(ctx context.Context, input string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个严格的质量审查员，擅长发现问题并提供改进建议。"),
		schema.UserMessage(input),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// DeveloperAgent 负责技术实现和代码编写。
type DeveloperAgent struct {
	chatModel model.ToolCallingChatModel
}

func NewDeveloperAgent(chatModel model.ToolCallingChatModel) *DeveloperAgent {
	return &DeveloperAgent{chatModel: chatModel}
}

func (a *DeveloperAgent) Name() string { return "Developer" }
func (a *DeveloperAgent) Role() string { return "负责代码开发和技术实现" }

func (a *DeveloperAgent) Process(ctx context.Context, input string) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage("你是一个经验丰富的软件开发工程师，擅长设计和实现高质量的代码。"),
		schema.UserMessage(input),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}
