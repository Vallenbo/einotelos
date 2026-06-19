package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// ReActAgent 维护一个工具注册表和 ChatModel 实例，是 ReAct 循环协调者。
type ReActAgent struct {
	chatModel model.ToolCallingChatModel
	tools     map[string]Tool
}

// NewReActAgent 初始化 Agent 并注册默认工具集。
func NewReActAgent(chatModel model.ToolCallingChatModel) *ReActAgent {
	agent := &ReActAgent{
		chatModel: chatModel,
		tools:     make(map[string]Tool),
	}

	agent.RegisterTool(&CalculatorTool{})
	agent.RegisterTool(&SearchTool{})
	agent.RegisterTool(&KnowledgeTool{})

	return agent
}

// RegisterTool 将工具注册到 Agent 的 map 中。
func (a *ReActAgent) RegisterTool(tool Tool) {
	a.tools[tool.Name()] = tool
}

// Solve 是 ReAct 循环的入口，接收问题描述和最大步数限制。
func (a *ReActAgent) Solve(ctx context.Context, question string, maxSteps int) (string, error) {
	systemPrompt := a.buildSystemPrompt()

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("问题: %s", question)),
	}

	for step := 1; step <= maxSteps; step++ {
		fmt.Printf("\n--- 步骤 %d ---\n", step)

		response, err := a.chatModel.Generate(ctx, messages)
		if err != nil {
			return "", fmt.Errorf("生成响应失败: %w", err)
		}

		fmt.Printf("Agent 思考:\n%s\n", response.Content)

		action, actionInput, observation := a.parseResponse(response.Content)

		if action == "Final Answer" {
			return actionInput, nil
		}

		if tool, exists := a.tools[action]; exists {
			result, err := tool.Execute(ctx, actionInput)
			if err != nil {
				observation = fmt.Sprintf("工具执行失败: %v", err)
			} else {
				observation = result
			}
			fmt.Printf("\n观察结果: %s\n", observation)
		} else if action != "" {
			observation = fmt.Sprintf("未知的工具: %s", action)
		}

		messages = append(messages, response)
		messages = append(messages, schema.UserMessage(fmt.Sprintf("Observation: %s", observation)))
	}

	return "达到最大步骤限制，未能找到答案", nil
}

// buildSystemPrompt 动态生成包含工具清单和 ReAct 格式说明的系统提示词。
func (a *ReActAgent) buildSystemPrompt() string {
	toolDescriptions := ""
	for _, tool := range a.tools {
		toolDescriptions += fmt.Sprintf("- %s: %s\n", tool.Name(), tool.Description())
	}

	return fmt.Sprintf(`你是一个使用 ReAct（Reasoning + Acting）模式的智能助手。

你可以使用以下工具：
%s

请按照以下格式回答问题：

Thought: 我需要思考如何解决这个问题
Action: [工具名称]
Action Input: [工具输入]
Observation: [工具返回的结果]
... (重复 Thought/Action/Action Input/Observation 多次)
Thought: 我现在知道最终答案了
Final Answer: [最终答案]

重要规则：
1. 每次只执行一个 Action
2. 必须等待 Observation 后再继续
3. 充分利用工具来获取信息
4. 当你确定答案时，使用 "Final Answer" 给出结论

现在开始！`, toolDescriptions)
}

// parseResponse 按行解析模型输出，提取 Action/Action Input/Final Answer 等关键字段。
func (a *ReActAgent) parseResponse(response string) (action, actionInput, observation string) {
	lines := strings.Split(response, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "Action:") {
			action = strings.TrimSpace(strings.TrimPrefix(line, "Action:"))
		} else if strings.HasPrefix(line, "Action Input:") {
			actionInput = strings.TrimSpace(strings.TrimPrefix(line, "Action Input:"))
		} else if strings.HasPrefix(line, "Final Answer:") {
			action = "Final Answer"
			actionInput = strings.TrimSpace(strings.TrimPrefix(line, "Final Answer:"))
			if i+1 < len(lines) {
				actionInput += "\n" + strings.Join(lines[i+1:], "\n")
			}
			break
		}
	}

	return action, actionInput, observation
}
