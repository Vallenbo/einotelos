package main

import "context"

type Document struct {
	ID      string
	Content string
	Meta    map[string]any
	Vector  []float32
}

func (d *Document) WithVector(v []float32) { d.Vector = v }

type Embedder interface {
	EmbedStrings(ctx context.Context, texts []string) ([][]float32, error)
}

type FakeEmbedder struct{}

func (e *FakeEmbedder) EmbedStrings(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for _, t := range texts {
		out = append(out, []float32{
			float32(len(t)),
			float32(len([]rune(t))),
			float32(t[0]),
			1.0,
		})
	}
	return out, nil
}
