package main

import (
	"context"
	"fmt"
)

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
