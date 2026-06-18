package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
)

// Document 自定义文档结构，比 schema.Document 多了 Vector 字段
type Document struct {
	ID      string
	Content string
	Meta    map[string]any
	Vector  []float32
}

func (d *Document) WithVector(v []float32) { d.Vector = v }

// Embedder 抽象出向量化能力，可替换为 ARK/Ollama 等真实实现
type Embedder interface {
	EmbedStrings(ctx context.Context, texts []string) ([][]float32, error)
}

type FakeEmbedder struct{}

func (e *FakeEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for _, t := range texts {
		// 用内容统计量做伪向量“假向量”：长度=4，用内容长度等特征填充
		out = append(out, []float32{
			float32(len(t)),
			float32(len([]rune(t))),
			float32(t[0]),
			1.0,
		})
	}
	return out, nil
}

// Options 通过函数选项模式让 Store 行为可配置
type Options struct {
	SubIndexes []string
	Embedding  Embedder
}

type Option func(*Options)

func WithSubIndexes(sub []string) Option {
	return func(o *Options) { o.SubIndexes = sub }
}
func WithEmbedding(emb Embedder) Option {
	return func(o *Options) { o.Embedding = emb }
}

// Indexer 定义核心接口：接收文档列表，返回存储 ID 列表
type Indexer interface {
	Store(ctx context.Context, docs []*Document, opts ...Option) ([]string, error)
}

// MemoryIndexer 用 map 模拟向量数据库，key 为 "subIndex:docID"
type MemoryIndexer struct {
	store map[string]*Document
}

func NewMemoryIndexer() *MemoryIndexer {
	return &MemoryIndexer{store: map[string]*Document{}}
}

func (mi *MemoryIndexer) Store(ctx context.Context, docs []*Document, opts ...Option) ([]string, error) {
	// 合并所有 Option 函数到同一个 Options 结构
	o := &Options{}
	for _, opt := range opts {
		opt(o)
	}
	if len(o.SubIndexes) == 0 {
		o.SubIndexes = []string{"default"}
	}

	// 若传入 Embedder 则在存储前先向量化，对应"先 Embedding 后 Index"的常见流水线
	if o.Embedding != nil {
		texts := make([]string, len(docs))
		for i, d := range docs {
			texts[i] = d.Content
		}
		vecs, err := o.Embedding.EmbedStrings(ctx, texts)
		if err != nil {
			return nil, err
		}
		for i, d := range docs {
			d.WithVector(vecs[i])
		}
	}

	// 每个文档写入每个 SubIndex，实现逻辑上的多空间隔离
	ids := make([]string, 0, len(docs))
	for _, d := range docs {
		if d.ID == "" {
			d.ID = hashID(d.Content)
		}
		ids = append(ids, d.ID)

		for _, sub := range o.SubIndexes {
			key := fmt.Sprintf("%s:%s", sub, d.ID)
			mi.store[key] = d
		}
	}
	return ids, nil
}

func hashID(s string) string {
	h := sha1.Sum([]byte(s))
	return hex.EncodeToString(h[:8])
}

func main() {
	ctx := context.Background()
	indexer := NewMemoryIndexer()

	docs := []*Document{
		{Content: "Eino Indexer lab doc A", Meta: map[string]any{"source": "lab"}},
		{Content: "Eino Indexer lab doc B", Meta: map[string]any{"source": "lab"}},
	}

	ids, err := indexer.Store(
		ctx,
		docs,
		// 同时写入两个 SubIndex 模拟双知识库，每个文档在两个索引下各有一条记录
		WithSubIndexes([]string{"kb_1", "kb_2"}),
		WithEmbedding(&FakeEmbedder{}),
	)
	if err != nil {
		panic(err)
	}

	fmt.Println("store ids:", ids)
	fmt.Println("doc[0] vector:", docs[0].Vector)
	fmt.Println("in-memory keys sample: kb_1:<id>, kb_2:<id>")
}
