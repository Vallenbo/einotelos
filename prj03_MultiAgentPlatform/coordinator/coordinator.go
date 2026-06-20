package coordinator

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/agents"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/executor"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/registry"
)

type Coordinator struct {
	chatModel *llm.ChatModel
	Registry  *registry.AgentRegistry
}

func NewCoordinator(model *llm.ChatModel, reg *registry.AgentRegistry) *Coordinator {
	return &Coordinator{
		chatModel: model,
		Registry:  reg,
	}
}

func (c *Coordinator) ExecuteTask(ctx context.Context, task string) (*TaskResult, error) {
	a, agentName, err := c.Registry.SelectBest(ctx, task, c.chatModel)
	if err != nil {
		return nil, fmt.Errorf("选择 Agent 失败: %w", err)
	}

	result, err := a.Process(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("Agent [%s] 执行失败: %w", agentName, err)
	}

	return &TaskResult{
		AgentName:  agentName,
		Result:     result,
		Confidence: 0.9,
	}, nil
}

func (c *Coordinator) ExecuteDecomposed(ctx context.Context, task string) (*DecomposedResult, error) {
	decomposer := executor.NewTaskDecomposer(c.chatModel)
	subtasks, err := decomposer.Decompose(ctx, task)
	if err != nil {
		return nil, fmt.Errorf("任务分解失败: %w", err)
	}

	exec := executor.NewParallelExecutor(c.chatModel, c.Registry)
	subResults, err := exec.ExecuteSubtasks(ctx, subtasks)
	if err != nil {
		return nil, fmt.Errorf("并行执行失败: %w", err)
	}

	summary, err := c.summarizeSubResults(ctx, task, subResults)
	if err != nil {
		return nil, fmt.Errorf("汇总失败: %w", err)
	}

	return &DecomposedResult{
		Task:     task,
		SubTasks: subResults,
		Summary:  summary,
	}, nil
}

func (c *Coordinator) ExecuteDebate(ctx context.Context, topic string, agentsArg []agents.Agent) (*DebateResult, error) {
	if len(agentsArg) != 2 {
		return nil, fmt.Errorf("辩论需要恰好 2 个 Agent，当前有 %d 个", len(agentsArg))
	}

	var arguments []DebateArgument

	argA, err := agentsArg[0].Process(ctx, fmt.Sprintf(
		"请就以下话题发表支持观点并进行论证：%s", topic))
	if err != nil {
		return nil, fmt.Errorf("Agent [%s] 辩论失败: %w", agentsArg[0].Name(), err)
	}
	arguments = append(arguments, DebateArgument{
		AgentName: agentsArg[0].Name(),
		Position:  "支持",
		Argument:  argA,
	})

	argB, err := agentsArg[1].Process(ctx, fmt.Sprintf(
		"请就以下话题发表反对观点，并针对对手的支持论据进行反驳：%s\n对方观点：%s", topic, argA))
	if err != nil {
		return nil, fmt.Errorf("Agent [%s] 辩论失败: %w", agentsArg[1].Name(), err)
	}
	arguments = append(arguments, DebateArgument{
		AgentName: agentsArg[1].Name(),
		Position:  "反对",
		Argument:  argB,
	})

	argA2, err := agentsArg[0].Process(ctx, fmt.Sprintf(
		"请针对对方的反对意见进行总结性回击，再次强化你的支持立场。\n对方反驳：%s", argB))
	if err != nil {
		return nil, fmt.Errorf("Agent [%s] 辩论失败: %w", agentsArg[0].Name(), err)
	}
	arguments = append(arguments, DebateArgument{
		AgentName: agentsArg[0].Name(),
		Position:  "支持（总结）",
		Argument:  argA2,
	})

	argB2, err := agentsArg[1].Process(ctx, fmt.Sprintf(
		"请针对对方的总结进行最终反驳，再次强化你的反对立场。\n对方总结：%s", argA2))
	if err != nil {
		return nil, fmt.Errorf("Agent [%s] 辩论失败: %w", agentsArg[1].Name(), err)
	}
	arguments = append(arguments, DebateArgument{
		AgentName: agentsArg[1].Name(),
		Position:  "反对（总结）",
		Argument:  argB2,
	})

	summary, err := c.summarizeDebate(ctx, topic, arguments)
	if err != nil {
		return nil, fmt.Errorf("总结辩论失败: %w", err)
	}

	return &DebateResult{
		Topic:     topic,
		Arguments: arguments,
		Summary:   summary,
	}, nil
}

func (c *Coordinator) summarizeSubResults(ctx context.Context, task string, results []executor.SubTaskResult) (string, error) {
	var parts []string
	for i, r := range results {
		parts = append(parts, fmt.Sprintf("[子任务 %d] %s\n执行者：%s\n结果：%s",
			i+1, r.SubTask, r.AgentName, r.Result))
	}

	prompt := fmt.Sprintf(
		`请将以下子任务的结果汇总为一份完整的分析报告。

原始任务：%s

%s

要求：
1. 先总结各子任务的关键结论
2. 找出各结论之间的关联和矛盾
3. 给出综合性的最终建议
请用中文撰写，结构清晰。`,
		task,
		strings.Join(parts, "\n\n"),
	)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个专业的分析汇总专家。"),
		schema.UserMessage(prompt),
	}

	resp, err := c.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM 汇总失败: %w", err)
	}

	return resp.Content, nil
}

func (c *Coordinator) summarizeDebate(ctx context.Context, topic string, arguments []DebateArgument) (string, error) {
	var parts []string
	for _, arg := range arguments {
		parts = append(parts, fmt.Sprintf("[%s - %s]\n%s", arg.AgentName, arg.Position, arg.Argument))
	}

	prompt := fmt.Sprintf(
		`请对以下辩论进行中立总结。

辩论主题：%s

辩论记录：
%s

要求：
1. 归纳双方的核心论点
2. 分析各方论据的优缺点
3. 给出中立的综合评判
4. 指出双方可能达成共识的领域
请用中文撰写。`,
		topic,
		strings.Join(parts, "\n\n"),
	)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个公正的辩论裁判和总结专家。"),
		schema.UserMessage(prompt),
	}

	resp, err := c.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM 总结失败: %w", err)
	}

	return resp.Content, nil
}
