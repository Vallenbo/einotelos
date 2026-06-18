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

// MultiAgentSystem 演示多 Agent 协作——多个专业化的 Agent 各司其职，由协调者统一调度。
// 与单 Agent 模式的核心区别是"分工协作"：每个 Agent 只负责自己擅长的领域，
// 避免单 Agent 因角色切换导致的上下文混乱。
func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例：所有 Agent 共享同一个 ChatModel，但通过不同的 system prompt 差异化角色。
	// 这种方式比"每个 Agent 一个模型实例"更节省资源。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 创建多 Agent 系统，注册 planner/researcher/writer/reviewer/developer 五个角色。
	// 角色划分依据是软件开发流程中的典型分工。
	system := NewMultiAgentSystem(chatModel)

	// 示例 1：软件开发任务——需要规划、开发、审查等多个角色协作完成。
	// 多 Agent 的优势在于"写代码"和"审代码"由不同角色担任，模拟真实团队的 Code Review 流程。
	fmt.Println("=== 示例 1: 软件开发任务 ===")
	task1 := "开发一个简单的待办事项管理应用"
	result1, err := system.ExecuteTask(ctx, task1)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result1)
	}

	// 示例 2：内容创作任务——需要研究、写作、审查三个角色配合。
	// 让 Researcher 先收集信息，Writer 再创作，Reviewer 最后审核，形成内容生产流水线。
	fmt.Println("\n=== 示例 2: 内容创作任务 ===")
	task2 := "为一家咖啡店写一篇营销文案"
	result2, err := system.ExecuteTask(ctx, task2)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result2)
	}

	// 示例 3：研究分析任务——需要规划研究方向、收集信息、分析总结。
	// 多 Agent 在此类任务中特别有效，因为每个 Agent 可专注于不同的分析维度。
	fmt.Println("\n=== 示例 3: 研究分析任务 ===")
	task3 := "分析人工智能在医疗领域的应用前景"
	result3, err := system.ExecuteTask(ctx, task3)
	if err != nil {
		log.Printf("任务执行失败: %v", err)
	} else {
		fmt.Printf("\n任务完成！\n结果:\n%s\n", result3)
	}
}

// Agent 定义了所有智能体的统一接口。三个方法分别用于：标识身份（Name）、
// 说明职责（Role）、执行任务（Process）。接口的设计支持在运行时动态增减 Agent。
type Agent interface {
	Name() string
	Role() string
	Process(ctx context.Context, input string) (string, error)
}

// MultiAgentSystem 是协调框架，管理所有 Agent 实例和协调者。
// 独立维护 agents map 和 coordinator 而非使用统一列表，
// 是因为 coordinator 的角色不同于普通 Agent——它负责任务分解和结果汇总。
type MultiAgentSystem struct {
	chatModel   model.ChatModel
	agents      map[string]Agent
	coordinator *CoordinatorAgent
}

// NewMultiAgentSystem 初始化 Agent 注册表和协调者。先注册所有专用 Agent，
// 再将 Agent 列表注入 Coordinator——因为 Coordinator 需要知道有哪些 Agent 可供调度。
func NewMultiAgentSystem(chatModel model.ChatModel) *MultiAgentSystem {
	system := &MultiAgentSystem{
		chatModel: chatModel,
		agents:    make(map[string]Agent),
	}

	// 注册五个专门化 Agent：规划者、研究者、写作者、审查者、开发者。
	// 每个 Agent 的名称作为 map key，供协调者按名查找和分配任务。
	system.agents["planner"] = NewPlannerAgent(chatModel)
	system.agents["researcher"] = NewResearcherAgent(chatModel)
	system.agents["writer"] = NewWriterAgent(chatModel)
	system.agents["reviewer"] = NewReviewerAgent(chatModel)
	system.agents["developer"] = NewDeveloperAgent(chatModel)

	// 协调者持有所有 Agent 的引用，负责任务分解、步骤编排和结果汇总。
	// CoordinatorAgent 是一个特殊 Agent——它不执行具体任务，只调度其他 Agent。
	system.coordinator = NewCoordinatorAgent(chatModel, system.agents)

	return system
}

// ExecuteTask 是系统入口：协调者创建计划→遍历计划步骤→各 Agent 按依赖顺序执行→汇总结果。
// 这种"先规划再执行"的模式比"逐步决策"更可控，因为计划可提前评审和调整。
func (s *MultiAgentSystem) ExecuteTask(ctx context.Context, task string) (string, error) {
	fmt.Printf("\n收到任务: %s\n", task)
	fmt.Println("协调者正在分析任务...")

	// 协调者根据任务描述和可用 Agent 资源生成多步执行计划。
	// 计划中每个步骤都指定了负责人和前置依赖。
	plan, err := s.coordinator.CreatePlan(ctx, task)
	if err != nil {
		return "", fmt.Errorf("创建计划失败: %w", err)
	}

	fmt.Printf("\n执行计划:\n%s\n", plan)

	// 按计划顺序执行每一步。依赖检查（DependsOn）确保前置步骤完成后再执行当前步骤。
	results := make(map[string]string)
	for _, step := range plan.Steps {
		fmt.Printf("\n--- 执行步骤: %s (负责人: %s) ---\n", step.Description, step.AgentName)

		agent, exists := s.agents[step.AgentName]
		if !exists {
			return "", fmt.Errorf("未找到 Agent: %s", step.AgentName)
		}

		// 如果当前步骤依赖前置步骤的结果，将前置结果拼入输入上下文。
		// 这种"接力"方式确保信息在不同 Agent 间正确传递。
		input := step.Description
		if step.DependsOn != "" {
			if prevResult, ok := results[step.DependsOn]; ok {
				input = fmt.Sprintf("%s\n\n前置步骤结果:\n%s", input, prevResult)
			}
		}

		// 将当前步骤的输入交给对应 Agent 处理，结果存入 results map 供后续步骤引用。
		result, err := agent.Process(ctx, input)
		if err != nil {
			return "", fmt.Errorf("Agent %s 处理失败: %w", agent.Name(), err)
		}

		results[step.ID] = result
		fmt.Printf("\n%s 完成工作:\n%s\n", agent.Name(), result)
	}

	// 所有步骤完成后，协调者收集各部分结果并汇总为最终输出。
	finalResult := s.coordinator.SummarizeResults(ctx, task, results)
	return finalResult, nil
}

// ExecutionPlan 包含一个有序的执行步骤列表。设计为独立类型而非内嵌在 MultiAgentSystem 中，
// 是为了支持"计划可序列化、可审计、可手动修改"——生产环境可能需要人工审核计划后再执行。
type ExecutionPlan struct {
	Steps []ExecutionStep
}

// ExecutionStep 定义单步任务：由哪个 Agent 执行什么操作，以及前置依赖。
// DependsOn 字段支持 DAG（有向无环图）形式的工作流编排。
type ExecutionStep struct {
	ID          string
	Description string
	AgentName   string
	DependsOn   string
}

// CoordinatorAgent 负责将复杂任务分解为有序步骤，并协调各 Agent 执行。
// 协调者是多 Agent 系统的"大脑"——团队专业度再高，缺乏高效协调也无法产出好结果。
type CoordinatorAgent struct {
	chatModel model.ChatModel
	agents    map[string]Agent
}

// NewCoordinatorAgent 将 Agent 注册表注入协调者，使其知晓有哪些"人力资源"可用。
func NewCoordinatorAgent(chatModel model.ChatModel, agents map[string]Agent) *CoordinatorAgent {
	return &CoordinatorAgent{
		chatModel: chatModel,
		agents:    agents,
	}
}

// CreatePlan 将任务描述发给 LLM，让模型根据可用 Agent 生成执行步骤。
// 使用 LLM 而非规则引擎做规划，是因为 LLM 能理解任务语义并做出灵活的 Agent 分配。
func (a *CoordinatorAgent) CreatePlan(ctx context.Context, task string) (*ExecutionPlan, error) {
	// 将 Agent 清单格式化为提示词的一部分，让 LLM "知道"有哪些专家可用及其职责。
	agentList := ""
	for name, agent := range a.agents {
		agentList += fmt.Sprintf("- %s: %s\n", name, agent.Role())
	}

	prompt := fmt.Sprintf(`作为协调者，请为以下任务制定执行计划：

任务: %s

可用的 Agent:
%s

请按照以下格式输出执行计划：
Step 1: [步骤描述] - Agent: [agent_name]
Step 2: [步骤描述] - Agent: [agent_name] - Depends on: Step 1
...

确保步骤之间的依赖关系清晰，每个步骤分配给最合适的 Agent。`, task, agentList)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个任务协调专家，擅长分解任务并分配给合适的团队成员。"),
		schema.UserMessage(prompt),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, err
	}

	// 将 LLM 输出的文本计划解析为 ExecutionPlan 结构体。
	// 当前解析逻辑较为简单，生产环境应使用 JSON 格式或更严格的解析器。
	plan := a.parsePlan(response.Content)
	return plan, nil
}

// parsePlan 将 LLM 输出的多行文本解析为结构化的 ExecutionPlan。
// 解析规则：以 "Step" 开头的行视为一个步骤，从行内提取 Agent 名称。
func (a *CoordinatorAgent) parsePlan(planText string) *ExecutionPlan {
	plan := &ExecutionPlan{ // 初始化空计划，后续按行解析填充
		Steps: []ExecutionStep{},
	}

	lines := strings.Split(planText, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Step") {
			// 当前为简化解析——按"Agent:"关键字分割提取 agent 名称。
			// 生产环境应考虑使用 JSON 或 YAML 格式输出计划，避免文本解析的脆弱性。
			step := ExecutionStep{
				ID:          fmt.Sprintf("step_%d", len(plan.Steps)+1),
				Description: line,
				AgentName:   "planner", // 默认值
			}

			// 从 "Step N: [描述] - Agent: [name]" 格式中提取 agent 名称。
			// 默认值设为 "planner" 作为兜底，防止解析失败导致步骤无法分配。
			if strings.Contains(line, "Agent:") {
				parts := strings.Split(line, "Agent:")
				if len(parts) > 1 {
					agentPart := strings.TrimSpace(parts[1])
					agentName := strings.Split(agentPart, " ")[0]
					agentName = strings.Trim(agentName, "[]")
					step.AgentName = agentName
				}
			}

			plan.Steps = append(plan.Steps, step)
		}
	}

	return plan
}

// SummarizeResults 将各步骤结果拼接为完整报告，调用方可直接输出或进一步处理。
func (a *CoordinatorAgent) SummarizeResults(ctx context.Context, task string, results map[string]string) string {
	summary := fmt.Sprintf("任务: %s\n\n", task)
	for id, result := range results {
		summary += fmt.Sprintf("%s:\n%s\n\n", id, result)
	}
	return summary
}

// PlannerAgent 负责需求分析和任务规划，是多 Agent 工作流的第一环。
// 它的输出（计划）直接影响后续所有 Agent 的工作质量。
type PlannerAgent struct {
	chatModel model.ChatModel
}

func NewPlannerAgent(chatModel model.ChatModel) *PlannerAgent {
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

// ResearcherAgent 负责信息收集和调研，为后续的 Writer/Developer 提供输入素材。
type ResearcherAgent struct {
	chatModel model.ChatModel
}

func NewResearcherAgent(chatModel model.ChatModel) *ResearcherAgent {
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

// WriterAgent 负责文案和文档创作，依赖 Researcher 提供的信息作为创作素材。
type WriterAgent struct {
	chatModel model.ChatModel
}

func NewWriterAgent(chatModel model.ChatModel) *WriterAgent {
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

// ReviewerAgent 负责质量审查，是流水线的最后一道关卡。
// 将审查分离为独立 Agent 而非让 Writer/Developer 自审，是因为"人（模型）很难发现自己的错误"。
type ReviewerAgent struct {
	chatModel model.ChatModel
}

func NewReviewerAgent(chatModel model.ChatModel) *ReviewerAgent {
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

// DeveloperAgent 负责技术实现和代码编写，通常需要结合 Planner 的规划和 Researcher 的研究成果。
type DeveloperAgent struct {
	chatModel model.ChatModel
}

func NewDeveloperAgent(chatModel model.ChatModel) *DeveloperAgent {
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
