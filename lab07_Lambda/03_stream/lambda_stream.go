package main

// 流式 Lambda 演示：将输入字符串按单词拆分后逐个流式输出。
// 流式处理适合 LLM 流式回答、大文件逐行处理等场景，
// 通过 schema.Pipe（Go channel 的封装）连接生产者 goroutine 和消费者，
// 实现发送端与接收端的异步解耦。

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// StreamableLambda 返回 StreamReader，而非直接返回结果
	// 内部用 goroutine 异步写入数据，让调用方通过 Recv() 按需消费
	lambda := compose.StreamableLambda(
		func(ctx context.Context, input string) (*schema.StreamReader[string], error) {
			words := strings.Fields(input)

			sr, sw := schema.Pipe[string](0)

			go func() {
				defer sw.Close()
				for _, w := range words {
					select {
					case <-ctx.Done():
						return
					default:
						// Send 返回 true 表示下游已关闭，停止写入避免 goroutine 泄漏
						closed := sw.Send(w, nil)
						if closed {
							return
						}
						time.Sleep(200 * time.Millisecond)
					}
				}
			}()

			return sr, nil
		},
	)

	chain := compose.NewChain[string, string]()
	chain.AppendLambda(lambda)

	runner, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}

	// Stream 方法触发执行并返回可迭代的流，调用方逐块处理而非等待完整结果
	stream, err := runner.Stream(ctx, "Eino Lambda makes custom logic easy")
	if err != nil {
		panic(err)
	}
	defer stream.Close()

	for {
		w, err := stream.Recv()
		if err != nil {
			break
		}
		fmt.Println("chunk:", w)
	}
}
