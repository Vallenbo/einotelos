package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/agents"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/config"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/coordinator"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/llm"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/protocol"
	"github.com/NuyoahCh/einotelos/prj03_MultiAgentPlatform/registry"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatal("加载配置失败:", err)
	}
	if cfg.LLM.ApiKey == "" {
		log.Fatal("请设置 config.yaml 中的 llm.api_key")
	}

	ctx := context.Background()

	chatModel, err := llm.NewChatModel(ctx, &cfg.LLM)
	if err != nil {
		log.Fatal("创建聊天模型失败:", err)
	}
	fmt.Println("✓ DeepSeek 聊天模型初始化成功")
	fmt.Println(strings.Repeat("=", 60))

	platform := registry.NewAgentRegistry()
	platform.Register(registry.AgentInfo{
		Name:         "CodeAgent",
		Description:  "软件开发专家，擅长编码、架构和调试",
		Capabilities: []string{"coding", "debugging", "architecture"},
		Agent:        agents.NewCodeAgent(chatModel),
	})
	platform.Register(registry.AgentInfo{
		Name:         "WriterAgent",
		Description:  "内容创作专家，擅长文案、文档和翻译",
		Capabilities: []string{"writing", "content_creation", "documentation"},
		Agent:        agents.NewWriterAgent(chatModel),
	})
	platform.Register(registry.AgentInfo{
		Name:         "AnalystAgent",
		Description:  "数据分析专家，擅长研究、策略和商业分析",
		Capabilities: []string{"analysis", "research", "strategy"},
		Agent:        agents.NewAnalystAgent(chatModel),
	})
	platform.Register(registry.AgentInfo{
		Name:         "PlannerAgent",
		Description:  "项目规划专家，擅长任务分解和资源调配",
		Capabilities: []string{"planning", "decomposition", "scheduling"},
		Agent:        agents.NewPlannerAgent(chatModel),
	})

	coord := coordinator.NewCoordinator(chatModel, platform)
	fmt.Println("✓ 多 Agent 协作平台就绪")
	fmt.Println("  已注册 Agent:")
	for _, info := range platform.ListAll() {
		fmt.Printf("    - %s: %s\n", info.Name, info.Description)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("【场景一】单一任务路由 —— 选择最佳 Agent 执行")
	fmt.Println(strings.Repeat("=", 60))

	task1 := "请用 Go 语言实现一个简单的 LRU 缓存，要求线程安全，并解释设计思路"
	fmt.Printf("\n任务: %s\n\n", task1)

	result1, err := coord.ExecuteTask(ctx, task1)
	if err != nil {
		log.Printf("场景一执行失败: %v", err)
	} else {
		fmt.Printf("→ 路由到: %s\n", result1.AgentName)
		fmt.Printf("→ 结果:\n%s\n", result1.Result)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("【场景二】任务分解 + 并行执行 —— 复杂任务拆分协作")
	fmt.Println(strings.Repeat("=", 60))

	task2 := "请为一家 SaaS 创业公司制定 Go-to-Market 策略，包括技术栈选型、市场定位和内容营销方案"
	fmt.Printf("\n任务: %s\n\n", task2)

	result2, err := coord.ExecuteDecomposed(ctx, task2)
	if err != nil {
		log.Printf("场景二执行失败: %v", err)
	} else {
		fmt.Printf("→ 拆分为 %d 个子任务:\n", len(result2.SubTasks))
		for i, st := range result2.SubTasks {
			fmt.Printf("  [子任务 %d] %s\n", i+1, st.SubTask)
			fmt.Printf("    执行者: %s\n", st.AgentName)
			fmt.Printf("    结果: %s\n", st.Result)
		}
		fmt.Printf("\n→ 综合汇总:\n%s\n", result2.Summary)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("【场景三】Agent 辩论 —— 多视角碰撞与总结")
	fmt.Println(strings.Repeat("=", 60))

	codeAgent := agents.NewCodeAgent(chatModel)
	analystAgent := agents.NewAnalystAgent(chatModel)
	debateTopic := "AI 编程助手是否会取代初级程序员？"

	fmt.Printf("\n辩论主题: %s\n", debateTopic)
	fmt.Printf("正方: %s（认为会取代）\n", analystAgent.Name())
	fmt.Printf("反方: %s（认为不会取代）\n", codeAgent.Name())
	fmt.Println()

	result3, err := coord.ExecuteDebate(ctx, debateTopic, []agents.Agent{analystAgent, codeAgent})
	if err != nil {
		log.Printf("场景三执行失败: %v", err)
	} else {
		fmt.Println("--- 辩论过程 ---")
		for i, arg := range result3.Arguments {
			fmt.Printf("\n[第 %d 轮] %s - %s:\n%s\n", i+1, arg.AgentName, arg.Position, arg.Argument)
		}
		fmt.Println()
		fmt.Println(strings.Repeat("-", 40))
		fmt.Printf("\n→ 协调器总结:\n%s\n", result3.Summary)
	}

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("多 Agent 协作平台演示完成")
	fmt.Println(strings.Repeat("=", 60))

	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("【附录】消息总线演示 —— Agent 间通信机制")
	fmt.Println(strings.Repeat("=", 60))

	bus := protocol.NewMessageBus()
	chA := bus.Receive("CodeAgent")
	chB := bus.Receive("AnalystAgent")

	bus.Send(protocol.Message{
		From:    "PlannerAgent",
		To:      "CodeAgent",
		Type:    "task",
		Content: "请评估以下技术方案的风险",
	})
	bus.Send(protocol.Message{
		From:    "PlannerAgent",
		To:      "AnalystAgent",
		Type:    "task",
		Content: "请分析市场数据并给出建议",
	})
	bus.Broadcast(protocol.Message{
		From:    "Coordinator",
		Type:    "query",
		Content: "各 Agent 汇报当前进度",
	})

	fmt.Printf("CodeAgent 收到: %s\n", (<-chA).Content)
	fmt.Printf("AnalystAgent 收到: %s\n", (<-chB).Content)
	fmt.Printf("CodeAgent 收到广播: %s\n", (<-chA).Content)
	fmt.Printf("AnalystAgent 收到广播: %s\n", (<-chB).Content)
}
