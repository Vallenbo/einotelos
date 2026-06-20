package registry

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/agents"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
)

type AgentInfo struct {
	Name         string
	Description  string
	Capabilities []string
	Agent        agents.Agent
}

type AgentRegistry struct {
	agents    map[string]agents.Agent
	agentList []AgentInfo
}

func NewAgentRegistry() *AgentRegistry {
	return &AgentRegistry{
		agents:    make(map[string]agents.Agent),
		agentList: make([]AgentInfo, 0),
	}
}

func (r *AgentRegistry) Register(info AgentInfo) {
	r.agents[info.Name] = info.Agent
	r.agentList = append(r.agentList, info)
}

func (r *AgentRegistry) FindByName(name string) (agents.Agent, bool) {
	a, ok := r.agents[name]
	return a, ok
}

func (r *AgentRegistry) FindByCapability(capability string) []agents.Agent {
	capability = strings.ToLower(capability)
	var result []agents.Agent
	for _, info := range r.agentList {
		for _, cap := range info.Capabilities {
			if strings.Contains(strings.ToLower(cap), capability) {
				result = append(result, info.Agent)
				break
			}
		}
	}
	return result
}

func (r *AgentRegistry) SelectBest(ctx context.Context, task string, chatModel *llm.ChatModel) (agents.Agent, string, error) {
	var agentDescriptions []string
	for _, info := range r.agentList {
		desc := fmt.Sprintf("- %s: %s，能力：[%s]",
			info.Name, info.Description, strings.Join(info.Capabilities, ", "))
		agentDescriptions = append(agentDescriptions, desc)
	}

	selectionPrompt := fmt.Sprintf(
		`你是一个任务路由器。请根据用户任务，从以下 Agent 中选择最合适的一个。

可用 Agent：
%s

用户任务：%s

请严格按以下 JSON 格式回复（不要包含其他内容）：
{"agent":"Agent名称","confidence":0.95,"reason":"选择理由"}`,
		strings.Join(agentDescriptions, "\n"),
		task,
	)

	messages := []*schema.Message{
		schema.SystemMessage("你是一个精确的任务路由器，只输出 JSON。"),
		schema.UserMessage(selectionPrompt),
	}

	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, "", fmt.Errorf("选择 Agent 失败: %w", err)
	}

	content := resp.Content
	var agentName string
	if _, err := fmt.Sscanf(content, `{"agent":"%s"`, &agentName); err != nil {
		for _, info := range r.agentList {
			if strings.Contains(content, info.Name) {
				agentName = info.Name
				break
			}
		}
	}

	if agentName == "" {
		return nil, "", fmt.Errorf("无法从 LLM 响应中解析 Agent 名称: %s", content)
	}

	a, ok := r.FindByName(agentName)
	if !ok {
		return nil, "", fmt.Errorf("未找到 Agent: %s", agentName)
	}

	return a, agentName, nil
}

func (r *AgentRegistry) ListAll() []AgentInfo {
	result := make([]AgentInfo, len(r.agentList))
	copy(result, r.agentList)
	return result
}
