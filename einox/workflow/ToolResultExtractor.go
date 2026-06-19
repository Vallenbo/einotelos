package workflow

import (
	"encoding/json"

	"github.com/cloudwego/eino/schema"
)

// ToolResultExtractor 工具结果提取器。
type ToolResultExtractor struct{}

func (e *ToolResultExtractor) Extract(msgs []*schema.Message) string {
	var results []map[string]any

	for _, m := range msgs {
		if m == nil || m.Content == "" {
			continue
		}

		var data map[string]any
		if err := json.Unmarshal([]byte(m.Content), &data); err == nil {
			results = append(results, data)
		} else {
			results = append(results, map[string]any{"result": m.Content})
		}
	}

	if len(results) == 0 {
		return "无结果"
	}

	b, _ := json.MarshalIndent(results, "", "  ")
	return string(b)
}
