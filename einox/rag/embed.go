package rag

import (
	"context"
	"math"
)

// Embedder 向量化接口。
// 将文本转为浮点数向量，供向量存储检索使用。
// 定义为接口而非具体类型，是为了支持不同的实现方式（模拟/Mock、第三方 API 等）。
type Embedder interface {
	EmbedStrings(ctx context.Context, texts []string) ([][]float64, error)
}

// MockEmbedder 模拟向量化器。
// 在开发阶段或没有真实 Embedding API 时使用。
// 它将文本的每个字符的 ASCII 值映射到向量维度上，再做归一化，得到一个确定性的"伪向量"。
type MockEmbedder struct {
	Dimension int
}

// NewMockEmbedder 创建模拟向量化器。
// dim 控制向量维度，维度越高能保留的文本特征越多。
func NewMockEmbedder(dim int) *MockEmbedder {
	return &MockEmbedder{Dimension: dim}
}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	vectors := make([][]float64, len(texts))
	for i, text := range texts {
		vectors[i] = e.generateVector(text)
	}
	return vectors, nil
}

func (e *MockEmbedder) generateVector(text string) []float64 {
	vec := make([]float64, e.Dimension)
	for i := 0; i < e.Dimension && i < len(text); i++ {
		vec[i] = float64(text[i]) / 255.0
	}
	// 归一化：让向量长度为 1，这样 cosineSimilarity 才能在 [0,1] 范围内有意义
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}
