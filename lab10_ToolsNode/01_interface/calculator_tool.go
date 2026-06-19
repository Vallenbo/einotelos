package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
)

func main() {
	ctx := context.Background()
	calculator := &CalculatorTool{}

	// 覆盖正常运算和边界情况（除零），验证工具在各种输入下的行为是否符合预期。
	testCases := []struct {
		operation string
		a, b      float64
	}{
		{"add", 10, 5},
		{"subtract", 10, 5},
		{"multiply", 10, 5},
		{"divide", 10, 5},
		{"divide", 10, 0}, // 测试除零边界：除数为 0 时应返回友好错误而非 panic
	}

	for _, v := range testCases {
		params := CalculatorParams{
			Operation: v.operation,
			A:         v.a,
			B:         v.b,
		}

		paramsJSON, _ := json.Marshal(params)
		result, err := calculator.InvokableRun(ctx, string(paramsJSON))
		if err != nil {
			log.Printf("执行失败: %v", err)
			continue
		}

		fmt.Printf("%s(%g, %g) = %s\\n", v.operation, v.a, v.b, result)
	}
}
