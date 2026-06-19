package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// CalculatorTool 通过实现 tool.BaseTool 接口（Info + InvokableRun）来定义一个计算器工具。
// 选择接口方式而非 utils.NewTool 函数式方式，是因为计算器需要处理多种运算和自定义错误返回值，
// 接口方式对复杂控制流更灵活。
type CalculatorTool struct{}

// Info 返回工具的元信息描述，供 LLM 理解工具的功能和参数格式。
// LLM 会根据这里的参数 schema 自动生成调用时的 JSON 参数。
func (t *CalculatorTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行基本的数学计算（加、减、乘、除）",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operation": {
				Type:     "string",
				Desc:     "运算类型: add(加), subtract(减), multiply(乘), divide(除)",
				Required: true,
			},
			"a": {
				Type:     "number",
				Desc:     "第一个数字",
				Required: true,
			},
			"b": {
				Type:     "number",
				Desc:     "第二个数字",
				Required: true,
			},
		}),
	}, nil
}

// InvokableRun 接收 JSON 参数的字符串表示，执行运算后返回 JSON 结果。
// 入参为字符串而非结构体，是因为 Eino 的 tool 调用链中参数序列化由框架统一处理。
func (t *CalculatorTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	// 第一步：将 JSON 字符串反序列化为 CalculatorParams。
	// 如果 LLM 生成的参数格式不正确，直接返回 Go error 终止流程。
	var params CalculatorParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("解析参数失败: %w", err)
	}

	// 第二步：根据 operation 字段路由到具体运算分支。
	// switch 结构便于日后扩展新的运算类型（如幂、取模等）。
	var result float64
	switch params.Operation {
	case "add":
		result = params.A + params.B
	case "subtract":
		result = params.A - params.B
	case "multiply":
		result = params.A * params.B
	case "divide":
		if params.B == 0 {
			resultJSON, _ := json.Marshal(CalculatorResult{
				Error: "除数不能为0",
			})
			return string(resultJSON), nil
		}
		result = params.A / params.B
	default:
		resultJSON, _ := json.Marshal(CalculatorResult{
			Error: "不支持的运算类型",
		})
		return string(resultJSON), nil
	}

	// 第三步：将计算结果序列化为 JSON 字符串。
	// 使用 CalculatorResult.Error 而非 Go error 返回，确保 LLM 能读到人类可读的错误描述。
	resultJSON, err := json.Marshal(CalculatorResult{
		Result: result,
	})
	if err != nil {
		return "", err
	}

	return string(resultJSON), nil
}
