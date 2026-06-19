package main

import (
	"context"
	"encoding/json"
	"fmt"
)

func main() {
	ctx := context.Background()
	dbTool := NewDatabaseQueryTool()

	// 覆盖三种典型场景：按 ID 查询、按名称查询、查不存在的记录。
	testCases := []QueryUserParams{
		{UserID: 1},
		{Name: "李四"},
		{UserID: 999}, // 测试不存在用户的场景：应返回友好消息而非错误
	}

	for _, tc := range testCases {
		paramsJSON, _ := json.Marshal(tc)
		result, err := dbTool.InvokableRun(ctx, string(paramsJSON))
		if err != nil {
			fmt.Printf("查询失败: %v\\n", err)
			continue
		}

		fmt.Printf("查询参数: %s\\n结果: %s\\n\\n", paramsJSON, result)
	}
}
