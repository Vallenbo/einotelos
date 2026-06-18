package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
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

type FileReaderParams struct {
	FilePath string `json:"filepath"`
}

type FileReaderResult struct {
	Content string `json:"content,omitempty"`
	Error   string `json:"error,omitempty"`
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

type FileWriterParams struct {
	FilePath string `json:"filepath"`
	Content  string `json:"content"`
}

type FileWriterResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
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

func main() {
	ctx := context.Background()

	// 先写入再读取，模拟 Agent 的"写文件→读文件→确认内容"工作流。
	writer := &FileWriterTool{}
	writeParams := FileWriterParams{
		FilePath: "test_output.txt",
		Content:  "Hello from Eino Tool!\\n这是测试内容。",
	}
	writeParamsJSON, _ := json.Marshal(writeParams)
	writeResult, err := writer.InvokableRun(ctx, string(writeParamsJSON))
	if err != nil {
		log.Fatalf("写入失败: %v", err)
	}
	fmt.Printf("写入结果: %s\\n", writeResult)

	// 读取刚写入的文件，验证读写一致性。
	reader := &FileReaderTool{}
	readParams := FileReaderParams{
		FilePath: "test_output.txt",
	}
	readParamsJSON, _ := json.Marshal(readParams)
	readResult, err := reader.InvokableRun(ctx, string(readParamsJSON))
	if err != nil {
		log.Fatalf("读取失败: %v", err)
	}
	fmt.Printf("读取结果: %s\\n", readResult)

	// 测试结束后清理临时文件，保持工作目录整洁。
	os.Remove("test_output.txt")
}
