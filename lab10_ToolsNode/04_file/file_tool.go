package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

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
