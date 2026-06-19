package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// 计算器工具：使用 utils.NewTool 快捷方式创建，适用于无需维持内部状态的纯函数工具。
var calculator = utils.NewTool(
	&schema.ToolInfo{
		Name: "calculator",
		Desc: "执行数学计算",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"expression": {
				Type:     "string",
				Desc:     "数学表达式，例如: 10 + 20",
				Required: true,
			},
		}),
	},
	func(ctx context.Context, params map[string]any) (string, error) {
		return fmt.Sprint(10 + 20), nil
	},
)

// 时间工具：无需输入参数，LLM 只需识别用户意图即可触发。
var timeTool = utils.NewTool(
	&schema.ToolInfo{
		Name:        "get_time",
		Desc:        "获取当前时间",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{}),
	},
	func(ctx context.Context, params map[string]any) (string, error) {
		return time.Now().Format("2006-01-02 15:04:05"), nil
	},
)
