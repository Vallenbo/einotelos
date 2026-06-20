package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type Ticket struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type TicketTool struct {
	mu      sync.Mutex
	tickets []Ticket
}

func NewTicketTool() *TicketTool {
	return &TicketTool{
		tickets: make([]Ticket, 0),
	}
}

type ticketCreateParams struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

func (t *TicketTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "create_ticket",
		Desc: "创建客服工单，用于记录用户投诉、售后申请、问题反馈等",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"title": {
				Type:     "string",
				Desc:     "工单标题，简要描述问题",
				Required: true,
			},
			"description": {
				Type:     "string",
				Desc:     "问题详细描述",
				Required: true,
			},
			"priority": {
				Type: "string",
				Desc: "优先级：low(低)、medium(中)、high(高)",
			},
		}),
	}, nil
}

func (t *TicketTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params ticketCreateParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("解析工单创建参数失败: %w", err)
	}

	if params.Title == "" {
		result, _ := json.Marshal(map[string]string{
			"error":   "参数缺失",
			"message": "工单标题不能为空",
		})
		return string(result), nil
	}
	if params.Description == "" {
		result, _ := json.Marshal(map[string]string{
			"error":   "参数缺失",
			"message": "问题描述不能为空",
		})
		return string(result), nil
	}

	if params.Priority == "" {
		params.Priority = "medium"
	}

	t.mu.Lock()
	ticketID := fmt.Sprintf("TK%d", time.Now().UnixMilli())
	ticket := Ticket{
		ID:          ticketID,
		Title:       params.Title,
		Description: params.Description,
		Priority:    params.Priority,
		Status:      "待处理",
		CreatedAt:   time.Now().Format("2006-01-02 15:04:05"),
	}
	t.tickets = append(t.tickets, ticket)
	t.mu.Unlock()

	resultJSON, err := json.Marshal(map[string]string{
		"ticket_id": ticket.ID,
		"status":    ticket.Status,
		"priority":  ticket.Priority,
		"message":   fmt.Sprintf("工单 '%s' 创建成功，客服将尽快处理", params.Title),
	})
	if err != nil {
		return "", fmt.Errorf("序列化工单结果失败: %w", err)
	}

	return string(resultJSON), nil
}
