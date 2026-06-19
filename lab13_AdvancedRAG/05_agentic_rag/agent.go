package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// AgenticRAG 将多个知识库作为工具注册到 Agent 中。
// 与 lab12 的 ReActAgent 不同，这里的工具是知识库检索器而非通用工具。
// 核心设计：Agent 在推理循环中自主选择查哪个知识库。
type AgenticRAG struct {
	chatModel model.ToolCallingChatModel
	tools     map[string]KnowledgeTool
}

// NewAgenticRAG 创建 Agentic RAG 实例并注册内置知识库。
func NewAgenticRAG(cm model.ToolCallingChatModel) *AgenticRAG {
	agent := &AgenticRAG{
		chatModel: cm,
		tools:     make(map[string]KnowledgeTool),
	}

	// 宠物知识库
	agent.RegisterTool(KnowledgeTool{
		Name:        "PetKnowledge",
		Description: "宠物饲养、品种推荐等相关知识。用于查询狗品种、饲养建议等",
		Knowledge: map[string]string{
			"金毛":   "金毛寻回犬性格温顺聪明，非常适合新手。但需要每天运动1小时以上，毛发需要定期梳理。",
			"泰迪":   "泰迪（贵宾犬）聪明易训，不易掉毛，体型小适合公寓，是新手养宠的热门选择。",
			"拉布拉多": "拉布拉多友善温和，容易训练，是最受欢迎的家庭犬之一。精力充沛，适合活跃的主人。",
			"柯基":   "柯基犬腿短可爱，性格活泼警觉。需要注意腰椎间盘突出的风险，不适合频繁爬楼梯。",
		},
	})

	// 医疗知识库
	agent.RegisterTool(KnowledgeTool{
		Name:        "MedicalKnowledge",
		Description: "宠物医疗、疫苗、健康等相关知识。用于查询疫苗接种、疾病等",
		Knowledge: map[string]string{
			"疫苗":   "犬类疫苗分为核心疫苗和非核心疫苗。核心疫苗包括狂犬病疫苗、联苗（犬瘟热、细小病毒等）。",
			"幼犬疫苗": "幼犬通常在6-8周龄开始接种第一针联苗，之后每3-4周加强一次，共3针。3月龄后接种狂犬疫苗。",
			"驱虫":   "幼犬每月驱虫一次，成年犬每3个月驱虫一次。体内外驱虫需要分别进行。",
		},
	})

	return agent
}

// RegisterTool 注册知识库工具。
func (a *AgenticRAG) RegisterTool(tool KnowledgeTool) {
	a.tools[tool.Name] = tool
}

// Ask 是 Agentic RAG 的入口方法。
// Agent 决定：是否检索、检索哪个库、结果是否满足需求。
func (a *AgenticRAG) Ask(ctx context.Context, question string, maxSteps int) (string, error) {
	systemPrompt := a.buildSystemPrompt()

	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("问题: %s", question)),
	}

	for step := 1; step <= maxSteps; step++ {
		response, err := a.chatModel.Generate(ctx, messages)
		if err != nil {
			return "", fmt.Errorf("生成失败: %w", err)
		}

		action, actionInput := a.parseResponse(response.Content)

		if action == "Final Answer" {
			return actionInput, nil
		}

		if action == "No Retrieval Needed" {
			return actionInput, nil
		}

		if tool, exists := a.tools[action]; exists {
			observation := tool.Query(actionInput)
			fmt.Printf("  [Step %d] Agent → 工具: %s | 输入: %s\n", step, action, actionInput)
			fmt.Printf("  [Step %d] 知识库 → %s\n", step, truncate(observation, 50))

			messages = append(messages, response)
			messages = append(messages, schema.UserMessage(fmt.Sprintf("Observation: %s", observation)))
		} else if action == "" {
			// 模型没有指定 action，仍在思考
			messages = append(messages, response)
		} else {
			observation := fmt.Sprintf("未知的知识库: %s。可用的知识库: PetKnowledge, MedicalKnowledge", action)
			messages = append(messages, response)
			messages = append(messages, schema.UserMessage(fmt.Sprintf("Observation: %s", observation)))
		}
	}

	return "达到最大步骤限制，未能找到完整答案", nil
}

func (a *AgenticRAG) buildSystemPrompt() string {
	var toolDesc strings.Builder
	for _, tool := range a.tools {
		toolDesc.WriteString(fmt.Sprintf("- %s: %s\n", tool.Name, tool.Description))
	}

	return fmt.Sprintf(`你是一个 Agentic RAG 助手。与传统 RAG 不同，你可以自主决定是否需要检索知识库。

可用知识库:
%s

工作流程:
1. 判断问题是否需要外部知识。
2. 如果需要，选择合适的知识库查询。
3. 如果知识库信息不足，尝试查询其他知识库。
4. 汇总信息回答用户。
5. 如果不需要检索（如常识性问题），直接回答。

格式:
Thought: 思考过程
Action: 知识库名称 (或 "Final Answer" 或 "No Retrieval Needed")
Action Input: 查询内容
Observation: 知识库返回结果
... (可重复多轮)
Thought: 我已获得足够信息
Final Answer: 最终回答

注意: 如果问题是常识性的(如数学计算、日常知识)，直接回答，不需要检索。
`, toolDesc.String())
}

func (a *AgenticRAG) parseResponse(response string) (action, input string) {
	lines := strings.Split(response, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Action:") {
			action = strings.TrimSpace(strings.TrimPrefix(line, "Action:"))
		} else if strings.HasPrefix(line, "Action Input:") {
			input = strings.TrimSpace(strings.TrimPrefix(line, "Action Input:"))
		} else if strings.HasPrefix(line, "Final Answer:") || strings.HasPrefix(line, "No Retrieval Needed:") {
			action = "Final Answer"
			if strings.HasPrefix(line, "No Retrieval Needed:") {
				action = "No Retrieval Needed"
			}
			input = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
			return action, input
		}
	}
	return action, input
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
