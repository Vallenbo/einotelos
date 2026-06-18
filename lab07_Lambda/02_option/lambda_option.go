package main

// Lambda Option 演示：为 Lambda 提供运行时可配置的选项。
// 基础 Lambda 处理逻辑固定，但实际场景需要根据调用上下文改变行为。
// InvokableLambdaWithOption 支持自定义 Option 类型，通过 compose.WithLambdaOption
// 将自定义 Option 桥接到 compose.Option 体系，保持 Chain.Invoke 接口统一。

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/compose"
)

// Options 定义了 Lambda 级别的运行时配置，与 compose.Option 解耦
type Options struct {
	Upper bool
}

type MyOption func(*Options)

func WithUpper() MyOption {
	return func(o *Options) {
		o.Upper = true
	}
}

func main() {
	ctx := context.Background()

	// InvokableLambdaWithOption 的第三个类型参数就是自定义 Option 类型
	// 每次 Invoke 时通过可变参数传入不同的 Option 组合，实现行为动态切换
	lambda := compose.InvokableLambdaWithOption(
		func(ctx context.Context, input string, opts ...MyOption) (string, error) {
			cfg := &Options{}
			for _, opt := range opts {
				opt(cfg)
			}

			if cfg.Upper {
				return strings.ToUpper(input), nil
			}
			return input, nil
		},
	)

	chain := compose.NewChain[string, string]()
	chain.AppendLambda(lambda)

	runner, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}

	// 不传选项时使用默认行为：原样返回
	out1, err := runner.Invoke(ctx, "hello eino")
	if err != nil {
		panic(err)
	}
	fmt.Println("default:", out1)

	// WithLambdaOption 将自定义 MyOption 包装为 compose.Option，Bridge 模式的应用
	out2, err := runner.Invoke(
		ctx,
		"hello eino",
		compose.WithLambdaOption(WithUpper()),
	)
	if err != nil {
		panic(err)
	}
	fmt.Println("with upper:", out2)
}
