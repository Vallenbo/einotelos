package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// FileReaderTool 实现文件读取功能的 tool，让 Agent 能读取本地文件。
// 设计为独立工具而非内置到 Agent 中，遵循"单一工具只做一件事"的原则，
// 也便于复用到不同的 Agent 配置中。
type FileReaderTool struct{}

func (t *FileReaderTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "read_file",
		Desc: "读取文件内容",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"filepath": {
				Type:     "string",
				Desc:     "文件路径",
				Required: true,
			},
		}),
	}, nil
}

func (t *FileReaderTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params FileReaderParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", err
	}

	// os.ReadFile 直接将整个文件读入内存，适合小文件场景。
	// 生产中使用时需添加文件大小限制和路径安全检查，防止路径穿越攻击。
	content, err := os.ReadFile(params.FilePath)
	if err != nil {
		result := FileReaderResult{
			Error: fmt.Sprintf("读取文件失败: %v", err),
		}
		resultJSON, _ := json.Marshal(result)
		return string(resultJSON), nil
	}

	result := FileReaderResult{
		Content: string(content),
	}
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return "", err
	}

	return string(resultJSON), nil
}
