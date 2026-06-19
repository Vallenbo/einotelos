package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// FileWriterTool 实现文件写入功能的 tool，与 FileReaderTool 配合使用。
// 读写分离的设计让 LLM 可以灵活组合它们完成文件处理工作流。
type FileWriterTool struct{}

func (t *FileWriterTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "write_file",
		Desc: "写入内容到文件",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"filepath": {
				Type:     "string",
				Desc:     "文件路径",
				Required: true,
			},
			"content": {
				Type:     "string",
				Desc:     "要写入的内容",
				Required: true,
			},
		}),
	}, nil
}

func (t *FileWriterTool) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	var params FileWriterParams
	if err := json.Unmarshal([]byte(argumentsInJSON), &params); err != nil {
		return "", err
	}

	// os.WriteFile 直接写入磁盘。生产环境应考虑：
	// 1. 写前先检查目录是否存在
	// 2. 使用临时文件+重命名保证写入原子性
	// 3. 限制写入路径防止覆盖系统文件
	err := os.WriteFile(params.FilePath, []byte(params.Content), 0644)

	var result FileWriterResult
	if err != nil {
		result = FileWriterResult{
			Success: false,
			Message: fmt.Sprintf("写入失败: %v", err),
		}
	} else {
		result = FileWriterResult{
			Success: true,
			Message: "写入成功",
		}
	}

	resultJSON, _ := json.Marshal(result)
	return string(resultJSON), nil
}
