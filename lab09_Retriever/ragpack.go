package main

import "github.com/cloudwego/eino/schema"

// RagPack 你在工程里最终想得到的"可喂给大模型的材料"
type RagPack struct {
	OriginalQuery string
	RewriteQuery  string
	Docs          []*schema.Document
	Context       string // 将多篇文档拼接为一段连续文本，方便直接嵌入 prompt
	HasKnowledge  bool
}
