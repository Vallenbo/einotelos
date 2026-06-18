package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// ReActAgent 实现 ReAct（Reasoning + Acting）模式——LLM 交替进行推理和工具调用。
// ReAct 的核心思想是：让模型在"思考→行动→观察→再思考"的循环中逐步逼近答案，
// 而非一次性生成完整回答，这对需要多步推理的工具调用场景尤其有效。
func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例：ReAct 模式需要模型支持工具调用（Function Calling）。
	// 模型的 tool calling 能力是 ReAct 循环的基础——模型必须能"自主决定"何时调用哪个工具。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 创建 ReAct Agent，内部注册了三类工具（计算、搜索、知识库），
	// 覆盖数学计算、信息检索、知识查询三种常见需求。
	agent := NewReActAgent(chatModel)

	// 示例 1：数学问题求解——验证 Agent 能否分解多步计算并正确执行。
	// 23-17+45 涉及加减两步，检验 Agent 的步骤拆分和计算器调用能力。
	fmt.Println("=== 示例 1: 数学问题求解 ===")
	question1 := "如果一个商店有 23 个苹果，卖出了 17 个，又进货 45 个，现在有多少个苹果？"
	answer1, err := agent.Solve(ctx, question1, 5)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer1)
	}

	// 示例 2：信息查询和推理——需要搜索 Python 的发布年份和创始人，再计算年龄。
	// 考验 Agent 组合多个工具结果进行进一步推理的能力。
	fmt.Println("\n=== 示例 2: 信息查询和推理 ===")
	question2 := "Python 是什么时候发布的？它的创始人是谁？这个人现在多大年纪？"
	answer2, err := agent.Solve(ctx, question2, 5)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer2)
	}

	// 示例 3：复杂多步骤任务——旅游规划需要同时涉及搜索、计算、知识推理。
	// maxSteps 设为 8 是因为此类任务通常需要更多轮次的工具调用。
	fmt.Println("\n=== 示例 3: 复杂的多步骤任务 ===")
	question3 := "帮我规划一个周末去北京旅游的行程，包括景点推荐、交通方式和预算估算。"
	answer3, err := agent.Solve(ctx, question3, 8)
	if err != nil {
		log.Printf("求解失败: %v", err)
	} else {
		fmt.Printf("\n最终答案: %s\n", answer3)
	}
}

// ReActAgent 维护一个工具注册表和 ChatModel 实例，是 ReAct 循环协调者。
// 设计为结构体而非全局函数，是为了支持多实例——不同任务可使用不同的模型和工具集。
type ReActAgent struct {
	chatModel model.ChatModel
	tools     map[string]Tool
}

// Tool 定义了 Agent 可调用的工具契约。三个方法分别用于：LLM 选择工具（Name）、
// 理解工具能力（Description）、执行具体操作（Execute）。与 Eino 的 tool.BaseTool
// 不同，此处简化了接口便于初学者理解 ReAct 的核心概念。
type Tool interface {
	Name() string
	Description() string
	Execute(ctx context.Context, input string) (string, error)
}

// NewReActAgent 初始化 Agent 并注册默认工具集。工具注册采用 map 结构而非数组，
// 是为了支持 O(1) 的名称查找——ReAct 循环中每步都需要按名字快速查找工具。
func NewReActAgent(chatModel model.ChatModel) *ReActAgent {
	agent := &ReActAgent{
		chatModel: chatModel,
		tools:     make(map[string]Tool),
	}

	// 注册三类工具：Calculator（计算）、Search（搜索）、Knowledge（知识库）。
	// 工具的选取原则：覆盖 Agent 最可能需要的三类能力——数学、信息检索、领域知识。
	agent.RegisterTool(&CalculatorTool{})
	agent.RegisterTool(&SearchTool{})
	agent.RegisterTool(&KnowledgeTool{})

	return agent
}

// RegisterTool 将工具注册到 Agent 的 map 中。同名工具后注册的覆盖先注册的，
func (a *ReActAgent) RegisterTool(tool Tool) {
	a.tools[tool.Name()] = tool
}

// Solve 是 ReAct 循环的入口，接收问题描述和最大步数限制。
// maxSteps 参数是防止无限循环的安全阀——即使 Agent 陷入死循环也能保证退出。
func (a *ReActAgent) Solve(ctx context.Context, question string, maxSteps int) (string, error) {
	// 在系统提示词中嵌入工具描述和 ReAct 格式模板。
	// 不将工具描述硬编码在 system prompt 中，而是动态拼接，便于增删工具时不修改提示词。
	systemPrompt := a.buildSystemPrompt()

	// 初始化消息列表：系统提示词 + 用户问题。后续每轮循环都将模型回答和观察结果追加至此。
	messages := []*schema.Message{
		schema.SystemMessage(systemPrompt),
		schema.UserMessage(fmt.Sprintf("问题: %s", question)),
	}

	// ReAct 循环：在 maxSteps 范围内重复"思考→行动→观察"过程，
	// 直到模型回复 "Final Answer" 或达到步数上限。
	for step := 1; step <= maxSteps; step++ {
		fmt.Printf("\n--- 步骤 %d ---\n", step)

		// 完整的消息历史发给模型，让模型在上下文基础上决定下一步行动。
		// 每一步都是全量发送而非增量，因为 LLM 是无状态的——它只看到当前消息列表。
		response, err := a.chatModel.Generate(ctx, messages)
		if err != nil {
			return "", fmt.Errorf("生成响应失败: %w", err)
		}

		fmt.Printf("Agent 思考:\n%s\n", response.Content)

		// 从模型回复中提取 Action 和 Action Input。parseResponse 使用字符串匹配，
		// 因为 ReAct 格式是固定的文本模板；生产环境可用 JSON 格式提升解析稳定性。
		action, actionInput, observation := a.parseResponse(response.Content)

		// 模型回复 "Final Answer:" 表示已得到结论，立即返回不再继续循环。
		if action == "Final Answer" {
			return actionInput, nil
		}

		// 根据模型选择的 Action 名称查找并执行对应工具。若工具不存在，返回友好的错误消息而非 panic。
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

		// Observation 作为用户消息追加到历史，让模型在下一轮能看到工具执行的结果。
		// 不加为系统消息或 AI 消息，是为了保持角色角色清晰——Observation 来自"外部世界"。
		messages = append(messages, response)
		messages = append(messages, schema.UserMessage(fmt.Sprintf("Observation: %s", observation)))
	}

	return "达到最大步骤限制，未能找到答案", nil
}

// buildSystemPrompt 动态生成包含工具清单和 ReAct 格式说明的系统提示词。
// 动态生成而非写死的原因是：工具列表可在运行时增减，写死会失去灵活性。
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
// 使用简单的字符串前缀匹配而非正则表达式，是因为 ReAct 格式足够规整，
// 且字符串匹配的性能和可读性更好。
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
			// 收集后续所有行作为答案的一部分
			if i+1 < len(lines) {
				actionInput += "\n" + strings.Join(lines[i+1:], "\n")
			}
			break
		}
	}

	return action, actionInput, observation
}

// CalculatorTool 实现 Tool 接口的计算器示例，用于多步数学运算。
type CalculatorTool struct{}

func (t *CalculatorTool) Name() string {
	return "Calculator"
}

func (t *CalculatorTool) Description() string {
	return "用于执行数学计算。输入应该是一个数学表达式，例如 '23 - 17 + 45'"
}

func (t *CalculatorTool) Execute(ctx context.Context, input string) (string, error) {
	// 实际项目应用使用 govaluate 或 expr 等表达式求值库。
	// 当前简化为固定格式输出，聚焦演示 ReAct 而非计算器本身。
	input = strings.ReplaceAll(input, " ", "")

	// 生产环境应接入真实表达式求值引擎（如 govaluate），此处仅做演示占位。
	return fmt.Sprintf("计算结果: %s = [计算结果]", input), nil
}

// SearchTool 模拟互联网搜索功能，实际应替换为 Google/Bing/Brave 等搜索引擎 API。
type SearchTool struct{}

func (t *SearchTool) Name() string {
	return "Search"
}

func (t *SearchTool) Description() string {
	return "用于搜索互联网信息。输入应该是搜索查询"
}

func (t *SearchTool) Execute(ctx context.Context, input string) (string, error) {
	// 生产环境应接入 SerpAPI / Bing Search API 等真实搜索引擎，当前返回占位符。
	return fmt.Sprintf("搜索 '%s' 的结果: [这里是搜索结果的摘要]", input), nil
}

// KnowledgeTool 模拟内部知识库查询，实际应接入向量数据库或知识图谱。
type KnowledgeTool struct{}

func (t *KnowledgeTool) Name() string {
	return "Knowledge"
}

func (t *KnowledgeTool) Description() string {
	return "用于查询内部知识库。输入应该是要查询的主题或问题"
}

func (t *KnowledgeTool) Execute(ctx context.Context, input string) (string, error) {
	// 生产环境应接入向量数据库（如 Redis/Milvus/Pinecone）做语义检索，当前用 map 硬编码做简单关键词匹配。
	knowledgeBase := map[string]string{
		"Python": "Python 是由 Guido van Rossum 在 1991 年创建的编程语言。",
		"北京":     "北京是中国的首都，有许多著名景点如故宫、长城、天安门等。",
	}

	for key, value := range knowledgeBase {
		if strings.Contains(input, key) {
			return value, nil
		}
	}

	return "知识库中未找到相关信息", nil
}
