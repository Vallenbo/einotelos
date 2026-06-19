package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// TimeTool 时间工具。
// 使用 utils.NewTool 快捷方式创建，演示第二种实现风格。
// 支持自定义时间格式和时区。
type TimeParams struct {
	Format   string `json:"format"`
	Timezone string `json:"timezone"`
}

type TimeResult struct {
	CurrentTime string `json:"current_time"`
	Timezone    string `json:"timezone"`
}

func NewTimeTool() tool.BaseTool {
	return utils.NewTool(
		&schema.ToolInfo{
			Name: "get_current_time",
			Desc: "获取当前时间，支持不同格式和时区",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"format": {
					Type: "string",
					Desc: "时间格式: date(日期), time(时间), datetime(日期时间), unix(时间戳)",
				},
				"timezone": {
					Type: "string",
					Desc: "时区，例如: Asia/Shanghai, America/New_York",
				},
			}),
		},
		func(ctx context.Context, params *TimeParams) (*TimeResult, error) {
			loc := time.Local
			if params.Timezone != "" {
				if l, err := time.LoadLocation(params.Timezone); err == nil {
					loc = l
				}
			}

			now := time.Now().In(loc)
			var result string

			switch params.Format {
			case "date":
				result = now.Format("2006-01-02")
			case "time":
				result = now.Format("15:04:05")
			case "unix":
				result = fmt.Sprintf("%d", now.Unix())
			default:
				result = now.Format("2006-01-02 15:04:05")
			}

			return &TimeResult{
				CurrentTime: result,
				Timezone:    loc.String(),
			}, nil
		},
	)
}
