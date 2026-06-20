package citation

import (
	"fmt"
	"strings"

	einoxrag "github.com/NuyoahCh/einotelos/einox/rag"
)

type SourceInfo struct {
	Title   string
	Snippet string
	Score   float64
}

type CitationFormatter struct{}

func (cf *CitationFormatter) FormatWithCitations(answer string, sources []*einoxrag.Document) string {
	if len(sources) == 0 {
		return answer
	}

	var b strings.Builder
	b.WriteString(answer)
	b.WriteString("\n\n---\n📚 参考来源:\n")

	for i, doc := range sources {
		info := cf.ExtractSourceInfo(doc)
		b.WriteString(fmt.Sprintf("[%d] %s", i+1, info.Title))
		if info.Snippet != "" {
			snippet := []rune(info.Snippet)
			if len(snippet) > 80 {
				snippet = snippet[:80]
				b.WriteString(fmt.Sprintf(" - %s...", string(snippet)))
			} else {
				b.WriteString(fmt.Sprintf(" - %s", string(snippet)))
			}
		}
		if info.Score > 0 {
			b.WriteString(fmt.Sprintf(" (相关度: %.2f)", info.Score))
		}
		b.WriteString("\n")
	}

	return b.String()
}

func (cf *CitationFormatter) ExtractSourceInfo(doc *einoxrag.Document) SourceInfo {
	info := SourceInfo{
		Score: doc.Score,
	}

	if doc.MetaData != nil {
		if title, ok := doc.MetaData["title"].(string); ok {
			info.Title = title
		} else if source, ok := doc.MetaData["source"].(string); ok {
			info.Title = source
		}
	}

	if info.Title == "" {
		if len(doc.ID) > 8 {
			info.Title = doc.ID[:8] + "..."
		} else {
			info.Title = doc.ID
		}
	}

	content := []rune(doc.Content)
	if len(content) > 100 {
		info.Snippet = string(content[:100])
	} else {
		info.Snippet = string(content)
	}

	return info
}
