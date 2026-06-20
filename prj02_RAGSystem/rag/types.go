package rag

import (
	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
)

type RAGResponse struct {
	Answer       string
	Sources      []*einoxrag.Document
	RewriteQuery string
}
