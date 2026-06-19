package main

// 两阶段检索：粗召 → 精排。
//
// 为什么需要重排序（Re-ranking）？
// 向量检索的 Top-K 结果中，通常只有前 2-3 个是真正相关的，后面都是"矮子里拔将军"。
// 重排序用更精确（但更慢）的模型对粗召结果重新打分，把真正相关的文档提到最前。
//
// 粗召阶段（第一轮）：向量检索，速度快，召回量大（Top-20 ~ Top-100）。
// 精排阶段（第二轮）：Cross-encoder 或 LLM 逐篇评估，速度慢但精度高（保留 Top-3 ~ Top-5）。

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

	// ---- 模拟文档库 ----
	knowledgeBase := []Doc{
		{ID: "d1", Content: "金毛寻回犬性格温顺，聪明可靠，对新手非常友好。需要每天运动1小时以上。"},
		{ID: "d2", Content: "泰迪犬体型小，不易掉毛，适合公寓饲养。训练难度低，适合首次养狗的人。"},
		{ID: "d3", Content: "疫苗分为一类苗和二类苗。一类苗由国家免费提供，包括卡介苗、乙肝疫苗等。"},
		{ID: "d4", Content: "柯基犬腿短身长，性格活泼警觉，但需注意腰椎间盘突出的风险。"},
		{ID: "d5", Content: "幼犬疫苗接种时间表：出生6-8周首次接种，之后每3-4周加强一次。"},
		{ID: "d6", Content: "拉布拉多犬友善温和，精力充沛，是非常受欢迎的家庭伴侣犬。"},
		{ID: "d7", Content: "德国牧羊犬聪明忠诚，工作能力强，但需要大量训练和社会化。"},
		{ID: "d8", Content: "法国斗牛犬性格温和，运动需求低，适合 apartment 生活但易有呼吸问题。"},
	}

	query := "适合新手的狗狗品种推荐"

	fmt.Println("===== 两阶段检索: 粗召 → LLM 精排 =====")
	fmt.Printf("Query: %s\n\n", query)

	// ---- Stage 1: 粗召 ----
	fmt.Println("--- Stage 1: 向量粗召 (Top-20) ---")
	coarseResults := coarseRetrieve(query, knowledgeBase, 20)
	for i, d := range coarseResults {
		fmt.Printf("  [%2d] %s (score=%.4f) %s\n", i+1, d.ID, d.Score, truncate(d.Content, 30))
	}

	// ---- Stage 2: LLM 精排 ----
	fmt.Println("\n--- Stage 2: LLM 精排 (Top-3) ---")
	reranked, err := llmRerank(ctx, chatModel, query, coarseResults, 3)
	if err != nil {
		log.Fatalf("精排失败: %v", err)
	}
	for i, d := range reranked {
		fmt.Printf("  [%d] %s (reason: %s)\n    %s\n", i+1, d.ID, d.Reason, d.Content)
	}

	fmt.Println("\n===== 分析 =====")
	fmt.Println("粗召阶段保证高召回，但噪音多（医疗类文档也被召回）。")
	fmt.Println("LLM 精排阶段能理解语义相关性，过滤掉不相关的文档。")
	fmt.Println("实际项目中 Cross-encoder（如 BGE-Reranker）比 LLM 快 10-100 倍。")
}
