package main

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
