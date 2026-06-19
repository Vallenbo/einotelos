package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// CalculatorTool 计算器工具。
// 支持基本四则运算、sqrt、pow。
// 为什么自己实现表达式求值而不引入第三方库：减少依赖，且教学目的下代码清晰更重要。
type CalculatorTool struct{}

type CalculatorParams struct {
	Expression string `json:"expression"`
}

type CalculatorResult struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

func (t *CalculatorTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行数学计算，支持加减乘除和基本数学函数",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"expression": {
				Type:     "string",
				Desc:     "数学表达式，例如: 10 + 20, 100 * 2, sqrt(16)",
				Required: true,
			},
		}),
	}, nil
}

func (t *CalculatorTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params CalculatorParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", fmt.Errorf("解析参数失败: %w", err)
	}

	result, err := evaluateExpression(params.Expression)
	if err != nil {
		res := CalculatorResult{Error: err.Error()}
		b, _ := json.Marshal(res)
		return string(b), nil
	}

	res := CalculatorResult{Result: fmt.Sprintf("%v", result)}
	b, _ := json.Marshal(res)
	return string(b), nil
}

// evaluateExpression 简单的表达式求值器。
// 仅用于教学演示，不支持运算符优先级和括号嵌套。
// 从右向左扫描运算符，保证减法/除法的顺序正确（如 "10 - 3" 先找到 "-"）。
func evaluateExpression(expr string) (float64, error) {
	expr = strings.TrimSpace(expr)
	expr = strings.ToLower(expr)

	if strings.HasPrefix(expr, "sqrt(") && strings.HasSuffix(expr, ")") {
		inner := expr[5 : len(expr)-1]
		val, err := strconv.ParseFloat(inner, 64)
		if err != nil {
			return 0, fmt.Errorf("无效的数字: %s", inner)
		}
		return math.Sqrt(val), nil
	}

	if strings.HasPrefix(expr, "pow(") && strings.HasSuffix(expr, ")") {
		inner := expr[4 : len(expr)-1]
		parts := strings.Split(inner, ",")
		if len(parts) != 2 {
			return 0, fmt.Errorf("pow 需要两个参数")
		}
		base, err := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		if err != nil {
			return 0, err
		}
		exp, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			return 0, err
		}
		return math.Pow(base, exp), nil
	}

	for _, op := range []string{"+", "-", "*", "/"} {
		if idx := strings.LastIndex(expr, op); idx > 0 {
			left, err := strconv.ParseFloat(strings.TrimSpace(expr[:idx]), 64)
			if err != nil {
				continue
			}
			right, err := strconv.ParseFloat(strings.TrimSpace(expr[idx+1:]), 64)
			if err != nil {
				continue
			}

			switch op {
			case "+":
				return left + right, nil
			case "-":
				return left - right, nil
			case "*":
				return left * right, nil
			case "/":
				if right == 0 {
					return 0, fmt.Errorf("除数不能为零")
				}
				return left / right, nil
			}
		}
	}

	return strconv.ParseFloat(expr, 64)
}
