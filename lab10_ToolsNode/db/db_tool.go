package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// DatabaseQueryTool 模拟数据库查询操作，展示如何让 Agent 通过 tool 访问结构化数据。
// 使用内存数据模拟而非真实数据库，是为了将课程焦点集中在"tool 接口设计"而非"数据库驱动配置"。
type DatabaseQueryTool struct {
	// 硬编码的用户表，模拟关系型数据库中的 users 表。
	// 生产环境应替换为真实的 SQL/NoSQL 查询，并接入连接池管理。
	users []User
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func NewDatabaseQueryTool() *DatabaseQueryTool {
	return &DatabaseQueryTool{
		users: []User{
			{ID: 1, Name: "张三", Email: "zhangsan@example.com", Age: 28},
			{ID: 2, Name: "李四", Email: "lisi@example.com", Age: 32},
			{ID: 3, Name: "王五", Email: "wangwu@example.com", Age: 25},
		},
	}
}

func (t *DatabaseQueryTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "query_user",
		Desc: "查询用户信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"user_id": {
				Type: "number",
				Desc: "用户ID",
			},
			"name": {
				Type: "string",
				Desc: "用户姓名",
			},
		}),
	}, nil
}

type QueryUserParams struct {
	UserID int    `json:"user_id,omitempty"`
	Name   string `json:"name,omitempty"`
}

func (t *DatabaseQueryTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params QueryUserParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", err
	}

	var results []User

	// 同时支持按 UserID 和 Name 查询，模拟 WHERE user_id=? OR name=? 的 SQL 语义。
	// UserID 匹配后使用 break（预期唯一），Name 匹配则继续扫描（可能多人同名）。
	for _, user := range t.users {
		if params.UserID > 0 && user.ID == params.UserID {
			results = append(results, user)
			break
		}
		if params.Name != "" && user.Name == params.Name {
			results = append(results, user)
		}
	}

	if len(results) == 0 {
		resultJSON, _ := json.Marshal(map[string]string{
			"message": "未找到匹配的用户",
		})
		return string(resultJSON), nil
	}

	resultJSON, err := json.Marshal(results)
	if err != nil {
		return "", err
	}

	return string(resultJSON), nil
}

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
