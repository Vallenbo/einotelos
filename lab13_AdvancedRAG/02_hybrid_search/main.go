package main

// Dense + Sparse 混合检索：
// 向量检索（Dense）擅长语义匹配——"狗狗"和"汪星人"都能命中；
// 关键词检索（Sparse/BM25）擅长精确匹配——"疫苗"必须出现"疫苗"二字。
// 混合检索将二者得分融合，兼顾语义理解与精确命中。
//
// 融合策略：
//   - RRF (Reciprocal Rank Fusion)：对排序位置取倒数加权，简单且无需分数归一化
//   - Weighted Sum：将向量分数和 BM25 分数归一化后加权求和

import (
	"context"
	"fmt"
)

func main() {
	ctx := context.Background()

	userQuery := "狗的常见品种有哪些？我想养一只适合新手的"

	knowledgeBase := []Doc{
		{ID: "doc1", Content: "金毛寻回犬性格温顺，适合新手饲养。需要每天运动1小时，毛发需要定期梳理。", Category: "宠物"},
		{ID: "doc2", Content: "泰迪犬（贵宾犬）聪明易训，不易掉毛，是城市新手养宠的热门选择。", Category: "宠物"},
		{ID: "doc3", Content: "疫苗分为一类疫苗和二类疫苗。一类疫苗免费强制接种，二类疫苗自愿付费。", Category: "医疗"},
		{ID: "doc4", Content: "柯基犬腿短可爱，性格活泼，但需要注意腰椎健康，不适合频繁爬楼梯。", Category: "宠物"},
		{ID: "doc5", Content: "幼犬疫苗接种程序：6-8周第一针，之后每隔3-4周加强，共3针。", Category: "医疗"},
		{ID: "doc6", Content: "拉布拉多犬友善温和，容易训练，是非常受欢迎的家庭犬和导盲犬品种。", Category: "宠物"},
	}

	fmt.Println("===== Dense 向量检索 =====")
	denseResults := denseRetrieve(ctx, userQuery, knowledgeBase)
	printResults("Dense", denseResults)

	fmt.Println("\n===== Sparse 关键词检索(BM25) =====")
	sparseResults := bm25Retrieve(userQuery, knowledgeBase)
	printResults("Sparse", sparseResults)

	fmt.Println("\n===== RRF 融合 (k=60) =====")
	rrfResult := rrfMerge(denseResults, sparseResults, 60)
	printResults("RRF", rrfResult)

	fmt.Println("\n===== Weighted Sum 融合 (dense=0.6, sparse=0.4) =====")
	weightedResult := weightedSumMerge(denseResults, sparseResults, 0.6, 0.4)
	printResults("Weighted", weightedResult)

	fmt.Println("\n===== 策略解读 =====")
	fmt.Println("• Dense 检索：语义匹配广，\"新手养狗\"能匹配金毛、泰迪、拉布拉多")
	fmt.Println("• Sparse 检索：精确匹配，命中含\"品种\"\"新手\"的文档")
	fmt.Println("• 混合检索：综合二者优势，相关文档排在更前")
}
