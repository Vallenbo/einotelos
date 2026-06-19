package main

// TransformableLambda 演示：流式输入 → 流式输出。
// 输入是 StreamReader，输出也是 StreamReader，每个数据块在流过时被实时转换。
// 不同于 Stream 模式（单输入→流输出），Transform 的输入本身也是流，
// 适合数据清洗、过滤、格式转换等逐元素处理场景。

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	// TransformableLambda 接收 StreamReader[string]，返回 StreamReader[string]。
	// 内部启动 goroutine，在消费输入流的同时将处理结果发送到输出流。
	// 输入流和输出流的长度不必一一对应——可以过滤、合并或拆分。
	lambda := compose.TransformableLambda(
		func(ctx context.Context, input *schema.StreamReader[string]) (*schema.StreamReader[string], error) {
			sr, sw := schema.Pipe[string](0)

			go func() {
				defer sw.Close()
				for {
					w, err := input.Recv()
					if err == io.EOF {
						break
					}
					if err != nil {
						return
					}
					// 实时转换：过滤掉短词，其余转大写后输出。
					if len(w) > 1 {
						sw.Send(strings.ToUpper(w), nil)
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

	// Transform 的触发方式：使用 runner.Stream 产生输入流，
	// 再用 runner.Transform 将输入流转换为输出流。
	sr, sw := schema.Pipe[string](0)

	go func() {
		defer sw.Close()
		for _, w := range []string{"Eino", "a", "Lambda", "b", "Transform", "c"} {
			sw.Send(w, nil)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	outStream, err := runner.Transform(ctx, sr)
	if err != nil {
		panic(err)
	}
	defer outStream.Close()

	fmt.Println("转换结果（过滤短词、转大写）:")
	for {
		w, err := outStream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Println(" ", w)
	}
}
