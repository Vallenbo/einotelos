package main

// Self-RAG / Corrective RAG：
// 传统 RAG 有个致命假设——检索回来的文档一定相关。但实际上向量检索经常召回来不相关的噪音。
// Self-RAG 让 LLM 对检索结果做"相关性判断"，不相关的文档要么丢弃、要么触发重新检索。
//
// 核心流程：
//   1. Retrieve：用 query 检索知识库
//   2. Relevance Check：LLM 判断每篇文档是否与 query 相关
//   3. If 相关 → 用作上下文生成答案
//   4. If 不相关且可重试 → 修改 query 重新检索（Corrective RAG）
//   5. If 不相关且已达重试上限 → 告知用户无相关信息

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

	// ---- 模拟知识库（含噪音）----
	docs := []string{
		"金毛寻回犬性格温顺，适合新手饲养，需要每天运动1小时。",
		"泰迪犬聪明不易掉毛，是城市新手养宠的热门选择。",
		"疫苗分为一类和二类疫苗，一类疫苗免费强制接种。",
		"柯基犬腿短可爱，但需注意腰椎健康。",
		"拉布拉多犬友善温和，容易训练，是非常受欢迎的家庭犬。",
		"巴黎是法国的首都，以埃菲尔铁塔和卢浮宫闻名于世。", // 噪音：不相关
		"苹果公司由史蒂夫·乔布斯创立于1976年。",    // 噪音：不相关
	}

	// ---- Self-RAG 流程 ----
	query := "适合新手养的狗狗推荐"
	fmt.Printf("用户问题: %s\n\n", query)

	// 模拟检索（代替真实的向量检索，便于演示相关性判断逻辑）
	candidates := simulatedRetrieve(query, docs)

	fmt.Println("检索到以下候选文档：")
	for i, d := range candidates {
		fmt.Printf("  [%d] %s\n", i+1, truncate(d, 40))
	}

	// 相关性判断 + 过滤
	fmt.Println("\n===== 相关性判断 =====")
	relevant, err := filterRelevant(ctx, chatModel, query, candidates)
	if err != nil {
		log.Fatalf("相关性判断失败: %v", err)
	}

	fmt.Printf("\n经过 Self-RAG 过滤后，保留 %d 篇相关文档:\n", len(relevant))
	for i, d := range relevant {
		fmt.Printf("  [%d] %s\n", i+1, d)
	}

	// 用过滤后的文档生成回答
	if len(relevant) == 0 {
		fmt.Println("\n没有找到相关信息。尝试 corrective RAG——改写 query 重试...")
		newQuery := rewriteQuery(ctx, chatModel, query)
		fmt.Printf("改写后 query: %s\n", newQuery)
		fmt.Println("(实际项目中会以新 query 重新执行检索+判断流程)")
		return
	}

	answer := generateAnswer(ctx, chatModel, query, relevant)
	fmt.Printf("\n===== 最终回答 =====\n%s\n", answer)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
