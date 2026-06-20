package main

import (
	"context"
	"fmt"
	"log"

	"github.com/NuyoahCh/einotelos/prj01_CustomerService/config"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/intent"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/knowledge"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/llm"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/memory"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/tools"
	"github.com/NuyoahCh/einotelos/prj01_CustomerService/workflow"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	ctx := context.Background()

	chatModel, err := llm.NewChatModel(ctx, &cfg.LLM)
	if err != nil {
		log.Fatalf("创建 ChatModel 失败: %v", err)
	}

	faqModule := knowledge.NewFAQModule(ctx, knowledge.NewMockEmbedder(cfg.FAQ.EmbedDim))
	if err := faqModule.InitKnowledge(ctx); err != nil {
		log.Fatalf("初始化 FAQ 知识库失败: %v", err)
	}

	orderTool := tools.NewOrderQueryTool()
	ticketTool := tools.NewTicketTool()

	mem := memory.NewConversationMemory(cfg.Memory.MaxTurns)
	intentClassifier := intent.NewIntentClassifier(chatModel)

	svc := workflow.NewCustomerService(&workflow.CustomerServiceConfig{
		ChatModel:        chatModel,
		FAQModule:        faqModule,
		OrderTool:        orderTool,
		TicketTool:       ticketTool,
		Memory:           mem,
		IntentClassifier: intentClassifier,
	})

	separator := "\n" + "============================================================"

	fmt.Println(separator)
	fmt.Println("【场景 a】FAQ 咨询 — 用户询问退货政策")
	fmt.Println(separator)
	handleScenario(ctx, svc, mem, "我想退货，你们的退货政策是什么？")

	fmt.Println(separator)
	fmt.Println("【场景 b】订单查询 — 用户询问订单状态")
	fmt.Println(separator)
	handleScenario(ctx, svc, mem, "帮我查一下订单号 ORD20240615001 的状态")

	fmt.Println(separator)
	fmt.Println("【场景 c】工单创建 — 用户要求创建投诉工单")
	fmt.Println(separator)
	handleScenario(ctx, svc, mem, "我要投诉，商品收到后发现有质量问题，请帮我创建一个投诉工单，紧急处理")

	fmt.Println(separator)
	fmt.Println("【场景 d】多轮对话 — 上下文关联问答")
	fmt.Println(separator)
	handleScenario(ctx, svc, mem, "你好，我之前买的手机屏幕有问题")
	handleScenario(ctx, svc, mem, "刚才说的那个问题，该怎么退换？")
}

func handleScenario(ctx context.Context, svc *workflow.CustomerService, mem *memory.ConversationMemory, query string) {
	intentLabel, err := svc.IntentClassifier.Classify(ctx, query)
	if err != nil {
		fmt.Printf("意图分类失败: %v\n", err)
		intentLabel = "general"
	}
	fmt.Printf("📋 用户: %s\n", query)
	fmt.Printf("🏷️  意图: %s\n", intentLabel)

	switch intentLabel {
	case "faq":
		context, docs, err := svc.FAQModule.Search(ctx, query)
		if err != nil {
			fmt.Printf("FAQ 检索失败: %v\n", err)
			return
		}
		fmt.Printf("📚 检索到 %d 条相关知识\n", len(docs))
		fmt.Printf("📖 知识上下文:\n%s\n", context)
		if len(docs) > 0 {
			fmt.Printf("💡 最相关: %s\n", docs[0].Content)
		}

	case "order_query":
		result, err := svc.HandleOrderQuery(ctx, query)
		if err != nil {
			fmt.Printf("订单查询失败: %v\n", err)
			return
		}
		fmt.Printf("📦 %s\n", result)

	case "create_ticket":
		result, err := svc.HandleCreateTicket(ctx, query)
		if err != nil {
			fmt.Printf("创建工单失败: %v\n", err)
			return
		}
		fmt.Printf("🎫 %s\n", result)

	default:
		resp, err := svc.HandleGeneral(ctx, query, mem.GetHistory())
		if err != nil {
			fmt.Printf("通用对话失败: %v\n", err)
			return
		}
		fmt.Printf("🤖 客服: %s\n", resp)
		mem.AddAssistantMessage(resp)
	}

	mem.AddUserMessage(query)
}
