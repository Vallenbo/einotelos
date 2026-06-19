package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
)

type Indexer interface {
	Store(ctx context.Context, docs []*Document, opts ...Option) ([]string, error)
}

type MemoryIndexer struct {
	store map[string]*Document
}

func NewMemoryIndexer() *MemoryIndexer {
	return &MemoryIndexer{store: map[string]*Document{}}
}

func (mi *MemoryIndexer) Store(ctx context.Context, docs []*Document, opts ...Option) ([]string, error) {
	o := &Options{}
	for _, opt := range opts {
		opt(o)
	}
	if len(o.SubIndexes) == 0 {
		o.SubIndexes = []string{"default"}
	}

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
