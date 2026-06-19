package main

// CollectableLambda 演示：流式输入 → 单值输出。
// 输入是一个 StreamReader（多条数据分段到达），
// Collect 内部通过 Recv 循环消费所有数据块，聚合为单个结果返回。
// 适合日志聚合、流式统计、分段数据拼接等场景。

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

	// CollectableLambda 接收 StreamReader[string]，循环 Recv 直到 EOF，
	// 将收到的所有单词拼接成一句话返回。
	lambda := compose.CollectableLambda(
		func(ctx context.Context, input *schema.StreamReader[string]) (string, error) {
			var words []string
			for {
				w, err := input.Recv()
				if err == io.EOF {
					break
				}
				if err != nil {
					return "", err
				}
				words = append(words, w)
			}
			return strings.Join(words, " ") + "。", nil
		},
	)

	chain := compose.NewChain[string, string]()
	chain.AppendLambda(lambda)

	runner, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}

	// Collect 模式的触发方式：用 runner.Stream 产生流式输入，
	// 再通过 runner.Collect 消费该流并聚合。
	//
	// 实际场景中流式输入可能来自上游节点（如流式 LLM），
	// 此处手动构造 StreamReader 模拟上游逐块发送数据。
	sr, sw := schema.Pipe[string](0)

	go func() {
		defer sw.Close()
		for _, w := range []string{"Lambda", "支持", "流式", "聚合"} {
			sw.Send(w, nil)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// Collect 接收 StreamReader[string]，返回 string。
	result, err := runner.Collect(ctx, sr)
	if err != nil {
		panic(err)
	}

	fmt.Println("聚合结果:", result)
}
