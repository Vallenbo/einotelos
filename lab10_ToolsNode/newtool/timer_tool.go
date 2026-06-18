package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/cloudwego/eino/components/tool/utils" // 引入 utils 包
	"github.com/cloudwego/eino/schema"
)

type TimeParams struct {
	Format string `json:"format"`
}

type TimeResult struct {
	CurrentTime string `json:"current_time"`
}

func GetCurrentTime(ctx context.Context, params *TimeParams) (*TimeResult, error) {
	now := time.Now()
	var result string
	switch params.Format {
	case "date":
		result = now.Format("2006-01-02")
	case "time":
		result = now.Format("15:04:05")
	default:
		result = now.Format("2006-01-02 15:04:05")
	}
	return &TimeResult{CurrentTime: result}, nil
}

func main() {
	ctx := context.Background()

	// utils.NewTool 将普通函数自动包装为 tool.BaseTool，省去手动实现 Info / InvokableRun 的样板代码。
	// 适合简单工具；复杂场景（需维持状态或自定义错误处理）仍应走接口方式。
	timeTool := utils.NewTool(&schema.ToolInfo{
		Name: "get_current_time",
		Desc: "获取当前时间",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"format": {
				Type:     schema.String,
				Desc:     "时间格式: date(日期), time(时间), datetime(日期时间)",
				Required: false,
			},
		}),
	}, GetCurrentTime)

	// 验证不同时间格式的输出是否符合预期，确保 Agent 使用时能得到正确的格式化字符串。
	testFormats := []string{"date", "time", "datetime", ""}
	for _, format := range testFormats {
		params := TimeParams{Format: format}
		b, _ := json.Marshal(params)
		// InvokableRun 是 Eino tool 的标准执行入口，接收序列化的 JSON 参数。
		outputJSON, err := timeTool.InvokableRun(ctx, string(b))
		if err != nil {
			log.Printf("执行失败: %v", err)
			continue
		}
		fmt.Printf("格式=%s, 结果=%s\\n", format, outputJSON)
	}
}
