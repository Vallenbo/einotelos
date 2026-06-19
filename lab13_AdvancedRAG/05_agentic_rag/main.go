package main

// Agentic RAG：Agent 驱动的检索增强生成。
//
// 传统 RAG 是被动的——每次 query 都执行"检索→生成"的固定流程。
// Agentic RAG 让 LLM Agent 自主决定：
//   - 是否需要检索（有些问题无需外部知识）
//   - 从哪里检索（知识库 / 搜索引擎 / 数据库）
//   - 检索什么（原始 query / 改写 query / 子问题分解）
//   - 检索结果是否足够（不够就继续检索或换来源）
//
// 本质上是将 lab09（RAG）和 lab12（ReAct Agent）的能力融合，
// 让 Agent 把"检索"作为工具之一，在推理循环中按需使用。

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
)

func main() {
	ctx := context.Background()

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("chatModel 初始化失败: %v", err)
	}

	// 创建 Agentic RAG Agent，注册两个知识库工具（宠物知识库、医疗知识库）。
	agent := NewAgenticRAG(chatModel)

	// 示例 1：需要检索宠物知识库的问题
	fmt.Println("===== 示例 1: 宠物知识库查询 =====")
	answer1, err := agent.Ask(ctx, "我想养一只对新手友好的狗，有什么推荐？", 5)
	if err != nil {
		log.Printf("回答失败: %v", err)
	} else {
		fmt.Printf("回答: %s\n", answer1)
	}

	// 示例 2：需要检索医疗知识库的问题
	fmt.Println("\n===== 示例 2: 医疗知识库查询 =====")
	answer2, err := agent.Ask(ctx, "幼犬疫苗什么时候打？", 5)
	if err != nil {
		log.Printf("回答失败: %v", err)
	} else {
		fmt.Printf("回答: %s\n", answer2)
	}

	// 示例 3：无需检索即可回答的问题
	fmt.Println("\n===== 示例 3: 无需检索 =====")
	answer3, err := agent.Ask(ctx, "1+1等于几？", 5)
	if err != nil {
		log.Printf("回答失败: %v", err)
	} else {
		fmt.Printf("回答: %s\n", answer3)
	}

	// 示例 4：需要检索多个知识库的复合问题
	fmt.Println("\n===== 示例 4: 多知识库复合查询 =====")
	answer4, err := agent.Ask(ctx, "我想养狗，但不确定哪种适合新手。另外幼犬需要打什么疫苗？", 8)
	if err != nil {
		log.Printf("回答失败: %v", err)
	} else {
		fmt.Printf("回答: %s\n", answer4)
	}
}
