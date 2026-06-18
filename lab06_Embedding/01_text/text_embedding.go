package main

// 文本 Embedding 演示：将自然语言文本转换为向量表示。
// Embedding 的核心目的是将非结构化文本映射到语义空间中的稠密向量，
// 使得语义相似的文本在向量空间中距离相近，这是 RAG 检索的基础。
// 本示例使用 ARK 的 Embedding API，对比语义相关和无关文本的相似度差异。

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
)

func main() {
	ctx := context.Background()

	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("ARK_EMBEDDING_MODEL"),
	})
	if err != nil {
		log.Fatalf("创建 Embedder 失败: %v", err)
	}

	// 前两个文本语义相近（都是编程语言介绍），第三个主题完全不同
	// 预期：相似度(text1, text2) >> 相似度(text1, text3)
	texts := []string{
		"Go 是一门编程语言",
		"Python 是一门编程语言",
		"今天天气真好",
	}

	vectors, err := embedder.EmbedStrings(ctx, texts)
	if err != nil {
		log.Fatalf("向量化失败: %v", err)
	}

	for i, text := range texts {
		fmt.Printf("文本 %d: %s\\n", i+1, text)
		fmt.Printf("  向量维度: %d\\n", len(vectors[i]))
		fmt.Printf("  前5维: %v\\n\\n", vectors[i][:5])
	}

	// 用余弦相似度验证语义关系：两个编程语言文本应远高于不相关文本
	similarity12 := cosineSimilarity(vectors[0], vectors[1])
	similarity13 := cosineSimilarity(vectors[0], vectors[2])

	fmt.Printf("文本1 和 文本2 的相似度: %.4f\\n", similarity12)
	fmt.Printf("文本1 和 文本3 的相似度: %.4f\\n", similarity13)
}

// 余弦相似度衡量两个向量方向的接近程度，取值范围 [-1, 1]，
// 值越接近 1 表示语义越相似。两个零向量视为完全不相似。
func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (sqrt(normA) * sqrt(normB))
}

func sqrt(x float64) float64 {
	return math.Sqrt(x)
}
