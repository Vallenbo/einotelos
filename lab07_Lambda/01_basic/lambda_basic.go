package main

// 基础 Lambda 演示：用最简单的 InvokableLambda 自定义处理逻辑。
// Lambda 是 Eino 编排中最基础的组件——任何"输入→输出"的纯函数都可以包装为 Lambda，
// 然后挂载到 Chain 或 Graph 中参与编排，而无需实现复杂的组件接口。

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/compose"
)

func main() {
	ctx := context.Background()

	// InvokableLambda 接受一个普通函数，自动包装为符合 compose.Chain 接口的组件
	// 这里做文本清理：去首尾空格 + 转小写，模拟数据预处理步骤
	lambda := compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			s := strings.TrimSpace(input)
			s = strings.ToLower(s)
			return s, nil
		},
	)

	chain := compose.NewChain[string, string]()
	chain.AppendLambda(lambda)

	// Compile 验证并构建可执行的 runner，类型不匹配时会在此报错
	runner, err := chain.Compile(ctx)
	if err != nil {
		panic(err)
	}

	out, err := runner.Invoke(ctx, "   HeLLo EinO   ")
	if err != nil {
		panic(err)
	}
	fmt.Println("cleaned:", out)
}
