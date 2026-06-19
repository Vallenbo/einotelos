package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	einox_tools "github.com/NuyoahCh/einotelos/einox/tools"
)

// ToolRequest 工具调用请求体。
type ToolRequest struct {
	Query string `json:"query"`
}

// handleTools 处理工具调用。
// 1. 绑定工具到模型（让模型知道可用工具）
// 2. 模型判断是否要调用工具（返回 ToolCalls）
// 3. 如果有工具调用，遍历执行并返回结果
// 4. 如果没有，直接返回模型生成的文本
func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ToolRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, ChatResponse{Error: "无效的请求"})
		return
	}

	ctx := r.Context()

	toolInfos, _ := einox_tools.GetToolInfos(ctx, s.tools)
	s.chatModel, _ = s.chatModel.WithTools(toolInfos)

	messages := []*schema.Message{
		schema.SystemMessage("根据用户需求使用工具：calculator(计算)、get_weather(天气)、get_current_time(时间)"),
		schema.UserMessage(req.Query),
	}

	response, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		writeJSON(w, ChatResponse{Error: err.Error()})
		return
	}

	if len(response.ToolCalls) > 0 {
		var results []string
		for _, tc := range response.ToolCalls {
			result := s.executeTool(ctx, tc.Function.Name, tc.Function.Arguments)
			results = append(results, fmt.Sprintf("[%s] %s", tc.Function.Name, result))
		}
		writeJSON(w, ChatResponse{Content: strings.Join(results, "\n")})
	} else {
		writeJSON(w, ChatResponse{Content: response.Content})
	}
}

func (s *Server) executeTool(ctx context.Context, name, args string) string {
	for _, t := range s.tools {
		info, _ := t.Info(ctx)
		if info.Name == name {
			if invokable, ok := t.(interface {
				InvokableRun(context.Context, string, ...tool.Option) (string, error)
			}); ok {
				result, err := invokable.InvokableRun(ctx, args)
				if err != nil {
					return fmt.Sprintf("错误: %v", err)
				}
				return result
			}
		}
	}
	return "工具未找到"
}
