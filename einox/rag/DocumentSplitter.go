package rag

import (
	"context"
	"strings"
)

// DocumentSplitter 文档分割器接口。
// 将长文档拆分成适合向量化和检索的短块。
// 分块大小直接影响检索精度：块太小丢失上下文，块太大降低相似度区分度。
type DocumentSplitter interface {
	Split(ctx context.Context, docs []*Document) ([]*Document, error)
}

// RecursiveSplitter 递归分割器。
// 先用段落分隔符（\n\n）分割，如果段落仍然超过 ChunkSize，再用句子分隔符（。、.）进一步分割。
// 这种"递归"策略比固定大小切分更智能：尽量在语义边界处分割，减少断句导致的语义丢失。
type RecursiveSplitter struct {
	ChunkSize    int      // 每个块的最大字符数
	ChunkOverlap int      // 相邻块的重叠字符数，用于保持上下文连贯
	Separators   []string // 分割符优先级列表，从高到低尝试
}

func NewRecursiveSplitter(chunkSize, overlap int) *RecursiveSplitter {
	return &RecursiveSplitter{
		ChunkSize:    chunkSize,
		ChunkOverlap: overlap,
		Separators:   []string{"\n\n", "\n", "。", ".", " "},
	}
}

func (s *RecursiveSplitter) Split(ctx context.Context, docs []*Document) ([]*Document, error) {
	var result []*Document

	for _, doc := range docs {
		chunks := s.splitText(doc.Content)
		for i, chunk := range chunks {
			newDoc := &Document{
				ID:      doc.ID + "_" + string(rune('a'+i)),
				Content: chunk,
				MetaData: map[string]any{
					"source":      doc.MetaData["source"],
					"chunk_index": i,
					"parent_id":   doc.ID,
				},
			}
			result = append(result, newDoc)
		}
	}

	return result, nil
}

// splitText 递归分割文本。
// 为什么先按段落再按句子：段落是自然的语义单元，优先保持段落完整。
// 仅在段落过长时才做二级分割，是一种"懒惰"策略——尽量少切分。
func (s *RecursiveSplitter) splitText(text string) []string {
	if len(text) <= s.ChunkSize {
		return []string{text}
	}

	var chunks []string
	currentChunk := ""

	paragraphs := strings.Split(text, "\n\n")

	for _, para := range paragraphs {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}

		if len(currentChunk)+len(para)+2 <= s.ChunkSize {
			if currentChunk != "" {
				currentChunk += "\n\n"
			}
			currentChunk += para
		} else {
			if currentChunk != "" {
				chunks = append(chunks, currentChunk)
			}

			if len(para) > s.ChunkSize {
				subChunks := s.splitLongParagraph(para)
				chunks = append(chunks, subChunks...)
				currentChunk = ""
			} else {
				currentChunk = para
			}
		}
	}

	if currentChunk != "" {
		chunks = append(chunks, currentChunk)
	}

	if s.ChunkOverlap > 0 && len(chunks) > 1 {
		chunks = s.addOverlap(chunks)
	}

	return chunks
}

func (s *RecursiveSplitter) splitLongParagraph(para string) []string {
	var chunks []string
	sentences := strings.Split(para, "。")

	currentChunk := ""
	for _, sent := range sentences {
		sent = strings.TrimSpace(sent)
		if sent == "" {
			continue
		}
		sent += "。"

		if len(currentChunk)+len(sent) <= s.ChunkSize {
			currentChunk += sent
		} else {
			if currentChunk != "" {
				chunks = append(chunks, currentChunk)
			}
			currentChunk = sent
		}
	}

	if currentChunk != "" {
		chunks = append(chunks, currentChunk)
	}

	return chunks
}

// addOverlap 在相邻块之间添加重叠文本。
// 为什么需要重叠：分割边界可能在句子中间，下一块的起始部分可能缺少上下文。
// 重叠策略从前一块的末尾取 overlap 字符拼接到当前块的开头。
// 这是一种简单的固定大小重叠，更复杂的实现可以按句子边界对齐。
func (s *RecursiveSplitter) addOverlap(chunks []string) []string {
	result := make([]string, len(chunks))
	result[0] = chunks[0]

	for i := 1; i < len(chunks); i++ {
		prev := chunks[i-1]
		overlap := ""
		if len(prev) > s.ChunkOverlap {
			overlap = prev[len(prev)-s.ChunkOverlap:]
		} else {
			overlap = prev
		}
		result[i] = overlap + chunks[i]
	}

	return result
}
