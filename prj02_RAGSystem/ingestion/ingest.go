package ingestion

import (
	"context"
	"fmt"
	"math"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
)

type SimpleEmbedder struct {
	Dimension int
}

func NewSimpleEmbedder(dim int) *SimpleEmbedder {
	return &SimpleEmbedder{Dimension: dim}
}

func (e *SimpleEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	vectors := make([][]float64, len(texts))
	for i, text := range texts {
		vectors[i] = e.generateVector(text)
	}
	return vectors, nil
}

func (e *SimpleEmbedder) generateVector(text string) []float64 {
	runes := []rune(text)
	vec := make([]float64, e.Dimension)
	for i := 0; i < e.Dimension; i++ {
		if len(runes) > 0 {
			idx := i % len(runes)
			vec[i] = float64(runes[idx]) / 65536.0
		}
	}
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

type DocumentIngester struct {
	splitter *einoxrag.RecursiveSplitter
	store    *einoxrag.MemoryVectorStore
	embedder einoxrag.Embedder
	allDocs  []*einoxrag.Document
}

func NewDocumentIngester(embedder einoxrag.Embedder) *DocumentIngester {
	return &DocumentIngester{
		splitter: einoxrag.NewRecursiveSplitter(500, 50),
		store:    einoxrag.NewMemoryVectorStore(),
		embedder: embedder,
	}
}

func (d *DocumentIngester) IngestText(ctx context.Context, id string, content string, metadata map[string]any) error {
	doc := &einoxrag.Document{
		ID:       id,
		Content:  content,
		MetaData: metadata,
	}

	d.allDocs = append(d.allDocs, doc)

	docs, err := d.splitter.Split(ctx, []*einoxrag.Document{doc})
	if err != nil {
		return fmt.Errorf("分割文档失败: %w", err)
	}

	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.Content
	}

	vectors, err := d.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return fmt.Errorf("向量化失败: %w", err)
	}

	for i, doc := range docs {
		doc.Vector = vectors[i]
	}

	if err := d.store.Add(ctx, docs); err != nil {
		return fmt.Errorf("存储失败: %w", err)
	}

	return nil
}

func (d *DocumentIngester) IngestDocuments(ctx context.Context, docs []*einoxrag.Document) error {
	for _, doc := range docs {
		if err := d.IngestText(ctx, doc.ID, doc.Content, doc.MetaData); err != nil {
			return fmt.Errorf("摄入文档 %s 失败: %w", doc.ID, err)
		}
	}
	return nil
}

func (d *DocumentIngester) IngestSampleData(ctx context.Context) {
	samples := []struct {
		id      string
		title   string
		content string
	}{
		{
			id:    "nn_basics",
			title: "神经网络基础",
			content: `神经网络是一种受生物神经系统启发的计算模型。它由大量相互连接的节点（神经元）组成，
这些节点分层排列。每一层的神经元接收上一层的输出，经过加权求和与激活函数变换后传递给下一层。

常见的神经网络类型包括：
1. 前馈神经网络（FNN）：信息单向流动，从输入层到输出层。
2. 卷积神经网络（CNN）：擅长图像处理，通过卷积核提取空间特征。
3. 循环神经网络（RNN）：适合序列数据，具有循环连接保留历史信息。

训练过程使用反向传播算法：计算损失函数对每个参数的梯度，然后用梯度下降法更新参数。
关键超参数包括学习率、批量大小、训练轮数等。`,
		},
		{
			id:    "transformer",
			title: "Transformer 架构详解",
			content: `Transformer 是 2017 年由 Vaswani 等人在论文《Attention Is All You Need》中提出的架构。
它完全基于注意力机制，摒弃了 RNN 的循环结构，使模型可以并行处理整个序列。

核心组件：
1. 自注意力机制（Self-Attention）：让序列中每个位置都能直接关注其他所有位置。
   计算公式：Attention(Q,K,V) = softmax(QK^T/√d_k)V
2. 多头注意力（Multi-Head Attention）：并行运行多个注意力头，捕获不同类型的关系。
3. 位置编码（Positional Encoding）：由于没有循环结构，需要用正弦/余弦函数编码位置信息。
4. 前馈网络（Feed-Forward Network）：对每个位置独立应用的全连接层。
5. 残差连接与层归一化：加速训练并缓解梯度消失。

Transformer 是 BERT、GPT、T5 等现代大语言模型的基础架构。`,
		},
		{
			id:    "rag_intro",
			title: "RAG 检索增强生成介绍",
			content: `RAG（Retrieval-Augmented Generation，检索增强生成）是一种结合信息检索与文本生成的技术。
它解决了纯 LLM 的两大痛点：知识截止日期和幻觉问题。

RAG 的典型流程：
1. 文档摄入：将知识库文档分割成适合检索的块（chunking）。
2. 向量化（Embedding）：用嵌入模型将文本块转为向量表示。
3. 存储：将向量存入向量数据库（如 FAISS、Milvus、Pinecone）。
4. 检索：用户提问时，将问题向量化，在向量库中搜索最相似的文档块。
5. 生成：将检索到的文档块作为上下文，与用户问题一起送入 LLM 生成回答。

关键参数：
- Chunk Size（分块大小）：太小丢失上下文，太大降低检索精度。
- Top-K：检索返回的文档块数量。
- Overlap：相邻块之间的重叠字符数，防止关键信息被切断。

高级 RAG 技术包括：混合检索（Dense + Sparse）、重排序（Rerank）、查询改写（Query Rewriting）、
HyDE（假设性文档嵌入）等。`,
		},
		{
			id:    "embedding_models",
			title: "文本嵌入模型",
			content: `文本嵌入（Text Embedding）是将文本映射为固定维度的浮点数向量的技术。
好的嵌入模型应该让语义相近的文本在向量空间中距离更近。

常用嵌入模型：
1. OpenAI text-embedding-3：支持 small/large 两种规格，维度 512 到 3072。
2. BGE（BAAI General Embedding）：中文表现优异的开源模型，旗舰模型 BGE-M3 支持多语言。
3. Cohere Embed：专注于多语言和长文本嵌入，支持上下文嵌入。
4. Sentence-BERT（SBERT）：基于 BERT 的孪生网络，专门优化了句子级语义相似度。

评估指标：
- MTEB（Massive Text Embedding Benchmark）：综合评测分类、聚类、检索、重排序等任务。
- BEIR：专注于信息检索场景的评测基准。

向量相似度计算：
- 余弦相似度（Cosine Similarity）：最常用，计算两个向量夹角的余弦值。
- 欧氏距离（Euclidean Distance）：计算向量在空间中的直线距离。
- 点积（Dot Product）：向量点乘，常用于归一化后的向量。`,
		},
		{
			id:    "llm_finetuning",
			title: "大语言模型微调",
			content: `大语言模型微调（Fine-tuning）是在预训练模型基础上，用特定领域的数据继续训练，
使模型适应特定任务或领域知识。

微调方法分类：
1. 全参数微调（Full Fine-tuning）：更新模型所有参数，效果好但资源消耗大。
2. 参数高效微调（PEFT）：
   - LoRA（Low-Rank Adaptation）：在权重矩阵旁添加低秩矩阵，只训练这些新参数。
   - QLoRA：结合 4-bit 量化的 LoRA，大幅降低显存需求。
   - Prefix Tuning：在输入前添加可训练的前缀向量。
   - Adapter：在 Transformer 层间插入小的适配器模块。
3. 指令微调（Instruction Tuning）：用指令-回答对训练模型遵循指令的能力。

微调流程：
1. 准备数据集：收集并清洗领域数据，转换为指令格式。
2. 选择基座模型：根据任务需求选择合适的基础模型。
3. 配置训练参数：学习率、批量大小、LoRA rank/alpha 等。
4. 训练与评估：监控损失曲线，在验证集上评估效果。
5. 模型合并与部署：将 LoRA 权重合并回原模型，或独立部署。`,
		},
		{
			id:    "prompt_engineering",
			title: "提示工程",
			content: `提示工程（Prompt Engineering）是设计和优化输入提示，以引导 LLM 生成期望输出的技术。
好的提示可以显著提升模型在零样本和少样本场景下的表现。

核心技巧：
1. 角色设定（Role Prompting）：给模型分配一个角色，如"你是一位资深 Python 开发者"。
2. 少样本提示（Few-shot Prompting）：在提示中提供几个示例，让模型学习输出格式。
3. 思维链（Chain-of-Thought, CoT）：引导模型逐步推理，在数学和逻辑任务中效果显著。
4. 结构化输出：明确指定输出格式（JSON、Markdown 表格等）。
5. 分步指令：将复杂任务分解为多个步骤，逐步引导模型完成。

进阶技术：
- ReAct（Reasoning + Acting）：让模型交替进行推理和行动，适合需要工具调用的场景。
- Tree-of-Thought（ToT）：维护多个推理分支，探索不同的解决方案路径。
- Self-Consistency：多次采样取多数表决，提高推理准确性。

常见陷阱：
- 提示过长导致模型忽略关键信息（Lost in the Middle 效应）。
- 过于模糊的指令导致输出不一致。
- 敏感信息注入导致提示泄露风险。`,
		},
		{
			id:    "hybrid_search",
			title: "混合检索技术",
			content: `混合检索（Hybrid Search）结合稠密检索（Dense）和稀疏检索（Sparse）的优势，
在实际 RAG 系统中广泛应用。

稠密检索（向量检索）：
- 将文本映射为稠密向量，计算余弦相似度。
- 优势：理解语义，同义词匹配（如"汪星人"能匹配"狗狗"）。
- 劣势：对精确词匹配不敏感，可能引入语义相近但无关的内容。

稀疏检索（关键词检索）：
- 基于词频统计，如 BM25、TF-IDF。
- 优势：精确匹配专有名词、代码、ID 等。
- 劣势：无法理解语义变体。

融合策略：
1. RRF（Reciprocal Rank Fusion）：
   score = Σ 1/(k + rank_i)，k 通常取 60。
   对排序位置取倒数加权，无需分数归一化，鲁棒性好。
2. Weighted Sum：将两种分数归一化后加权求和。
3. 级联（Cascade）：先粗排（向量检索召回大量候选），再精排（关键词过滤或重排序）。

应用场景：
- 电商搜索：商品名精确匹配 + 语义相似商品推荐。
- 法律文档检索：法条编号精确匹配 + 案情语义匹配。
- 代码搜索：函数名/变量名精确匹配 + 功能语义搜索。`,
		},
		{
			id:    "vector_databases",
			title: "向量数据库",
			content: `向量数据库是专门用于存储和检索高维向量数据的数据库系统。
它是 RAG 系统的核心基础设施之一。

主流向量数据库：
1. FAISS（Facebook AI Similarity Search）：Meta 开源，性能极致，支持 GPU 加速。
2. Milvus：云原生向量数据库，支持混合查询和分布式部署。
3. Pinecone：全托管向量数据库，免运维，适合快速原型。
4. Weaviate：开源向量数据库，内置 GraphQL 和 RESTful API。
5. Qdrant：Rust 实现，高性能，支持过滤条件。
6. Chroma：轻量级向量数据库，适合开发和测试。

索引方法：
- Flat：暴力搜索，精确但慢，适合小规模数据。
- IVF（Inverted File Index）：聚类后先找最近的簇再搜索，大幅加速。
- HNSW（Hierarchical Navigable Small World）：图索引，查询速度快，召回率高。
- PQ（Product Quantization）：有损压缩向量，节省内存。

关键选型因素：
- 数据规模：10 万以下任何方案都可以，百万级别需要分布式。
- 查询延迟：HNSW > IVF > Flat。
- 召回精度：Flat 最高，HNSW 接近，IVF 略低。
- 运维成本：自托管（Milvus/FAISS）vs 全托管（Pinecone）。`,
		},
	}

	for _, s := range samples {
		metadata := map[string]any{
			"source": "sample_data",
			"title":  s.title,
		}
		if err := d.IngestText(ctx, s.id, s.content, metadata); err != nil {
			fmt.Printf("⚠ 摄入示例文档 %s 失败: %v\n", s.id, err)
		}
	}

	fmt.Printf("✅ 已摄入 %d 篇 AI/ML 知识文档到知识库\n", len(samples))
}

func (d *DocumentIngester) GetStore() *einoxrag.MemoryVectorStore {
	return d.store
}

func (d *DocumentIngester) GetAllDocs() []*einoxrag.Document {
	return d.allDocs
}
