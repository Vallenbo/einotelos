package tools

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// SearchTool 搜索工具（模拟）。
// 与 TimeTool 一样使用 utils.NewTool 快捷方式。
// 标记为"模拟"避免用户误以为有真实搜索能力。
type SearchParams struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

type SearchResult struct {
	Results []SearchItem `json:"results"`
	Total   int          `json:"total"`
}

type SearchItem struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	URL     string `json:"url"`
}

func NewSearchTool() tool.BaseTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "web_search",
			Desc: "搜索网络信息（模拟）",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"query": {
					Type:     "string",
					Desc:     "搜索关键词",
					Required: true,
				},
				"limit": {
					Type: "integer",
					Desc: "返回结果数量，默认3",
				},
			}),
		},
		func(ctx context.Context, params *SearchParams) (*SearchResult, error) {
			limit := params.Limit
			if limit <= 0 {
				limit = 3
			}

			results := []SearchItem{
				{
					Title:   fmt.Sprintf("关于 %s 的介绍", params.Query),
					Snippet: fmt.Sprintf("这是关于 %s 的详细介绍...", params.Query),
					URL:     "https://example.com/1",
				},
				{
					Title:   fmt.Sprintf("%s 最新资讯", params.Query),
					Snippet: fmt.Sprintf("最新的 %s 相关新闻和动态...", params.Query),
					URL:     "https://example.com/2",
				},
				{
					Title:   fmt.Sprintf("%s 使用指南", params.Query),
					Snippet: fmt.Sprintf("如何使用 %s 的完整指南...", params.Query),
					URL:     "https://example.com/3",
				},
			}

			if limit < len(results) {
				results = results[:limit]
			}

			return &SearchResult{
				Results: results,
				Total:   len(results),
			}, nil
		},
	)
}
