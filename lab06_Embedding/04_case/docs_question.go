package main

// 文档问答系统：将 Embedding、向量检索和 LLM 生成封装为可复用的 DocumentQA 结构体。
// 这是 RAG 的完整工程化实现：支持先加载知识库，再以交互方式提问，
// 每次查询自动检索最相关的 Top-3 文档，基于检索结果生成回答。
// 0.7 的相似度阈值过滤掉低质量匹配，避免误导 LLM。

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

// DocumentQA 封装了 RAG 三步：向量化 → 检索 → 生成
// 内部维护文档和对应的向量缓存，避免每次查询重新 Embedding
type DocumentQA struct {
	embedder  *ark.Embedder
	chatModel *deepseek.ChatModel
	documents []*schema.Document
	vectors   [][]float64
}

func NewDocumentQA(arkAPIKey, arkModel, deepseekAPIKey string) (*DocumentQA, error) {
	ctx := context.Background()

	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: arkAPIKey,
		Model:  arkModel,
	})
	if err != nil {
		return nil, err
	}

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  deepseekAPIKey,
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		return nil, err
	}

	return &DocumentQA{
		embedder:  embedder,
		chatModel: chatModel,
	}, nil
}

// LoadDocuments 接收文档列表并批量向量化，结果缓存在内存中
// 批量 Embedding 比逐个调用更高效（减少网络往返次数）
func (qa *DocumentQA) LoadDocuments(ctx context.Context, docs []*schema.Document) error {
	fmt.Printf("正在加载 %d 个文档...\\n", len(docs))

	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.Content
	}

	vectors, err := qa.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return err
	}

	qa.documents = docs
	qa.vectors = vectors

	fmt.Printf("成功加载并向量化 %d 个文档\\n", len(docs))
	return nil
}

// Query 执行完整检索生成流程：
// 1. 将用户问题向量化
// 2. 与所有文档向量计算余弦相似度
// 3. 取 Top-3 且相似度 > 0.7 的文档
// 4. 注入 System Prompt 让 LLM 基于检索结果回答
func (qa *DocumentQA) Query(ctx context.Context, question string) (string, error) {
	questionVectors, err := qa.embedder.EmbedStrings(ctx, []string{question})
	if err != nil {
		return "", err
	}
	questionVector := questionVectors[0]

	type docScore struct {
		doc   *schema.Document
		score float64
	}

	scores := make([]docScore, len(qa.documents))
	for i := range qa.documents {
		similarity := cosineSimilarity(questionVector, qa.vectors[i])
		scores[i] = docScore{
			doc:   qa.documents[i],
			score: similarity,
		}
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	// 0.7 阈值确保只使用足够相关的文档，避免噪声影响回答质量
	topDocs := make([]*schema.Document, 0, 3)
	for i := 0; i < 3 && i < len(scores); i++ {
		if scores[i].score > 0.7 {
			topDocs = append(topDocs, scores[i].doc)
		}
	}

	if len(topDocs) == 0 {
		return "抱歉，我在文档中找不到相关信息。", nil
	}

	context := "相关文档内容：\\n\\n"
	for i, doc := range topDocs {
		context += fmt.Sprintf("%d. %s\\n\\n", i+1, doc.Content)
	}

	messages := []*schema.Message{
		schema.SystemMessage(fmt.Sprintf(`你是一个专业的文档问答助手。
请根据以下文档内容回答用户问题。如果文档中没有相关信息，请如实告知。

%s`, context)),
		schema.UserMessage(question),
	}

	response, err := qa.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

func main() {
	qa, err := NewDocumentQA(
		os.Getenv("ARK_API_KEY"),
		os.Getenv("ARK_EMBEDDING_MODEL"),
		os.Getenv("DEEPSEEK_API_KEY"),
	)
	if err != nil {
		log.Fatalf("创建问答系统失败: %v", err)
	}

	// 知识库涵盖 Eino 框架的核心概念，用户可提问任何 Eino 相关问题
	docs := []*schema.Document{
		{Content: "Eino 是基于 Go 语言的 AI 应用开发框架，由字节跳动开源。"},
		{Content: "Eino 提供了 ChatModel、Embedding、Retriever 等丰富的组件。"},
		{Content: "Eino 支持 Chain 和 Graph 两种编排方式，可以灵活组合组件。"},
		{Content: "React Agent 是 Eino 中的智能代理，能够自主调用工具完成任务。"},
		{Content: "Eino 支持多种大模型，包括 OpenAI、ARK、Ollama 等。"},
	}

	ctx := context.Background()
	if err := qa.LoadDocuments(ctx, docs); err != nil {
		log.Fatalf("加载文档失败: %v", err)
	}

	// 交互式循环，用户可连续提问，每次查询独立执行检索和生成
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\\n=== 文档问答系统（输入 'exit' 退出）===")

	for {
		fmt.Print("问题: ")
		if !scanner.Scan() {
			break
		}

		question := strings.TrimSpace(scanner.Text())
		if question == "exit" {
			fmt.Println("再见！")
			break
		}

		if question == "" {
			continue
		}

		answer, err := qa.Query(ctx, question)
		if err != nil {
			fmt.Printf("查询失败: %v\\n", err)
			continue
		}

		fmt.Printf("\\n回答: %s\\n\\n", answer)
	}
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

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
