package callback

import (
	"context"
	"log"
	"time"
)

// LoggingCallback 日志回调：将模型调用的关键信息输出到日志。
// 开启 Verbose 后会打印输入消息摘要、响应内容、耗时和 Token 用量。
// 为什么不直接 println：使用 log 包可以获得标准的时间戳和线程安全输出。
type LoggingCallback struct {
	Verbose bool
}

// OnStart 在模型调用开始时触发。
// 通过 context.WithValue 将开始时间传递给 OnEnd，避免使用全局变量。
func (c *LoggingCallback) OnStart(ctx context.Context, info *RunInfo, input *CallbackInput) context.Context {
	if c.Verbose {
		log.Printf("[Callback] 开始调用模型")
		log.Printf("  消息数量: %d", len(input.Messages))
		for i, msg := range input.Messages {
			log.Printf("  [%d] %s: %s", i, msg.Role, truncate(msg.Content, 50))
		}
	}
	return context.WithValue(ctx, "start_time", time.Now())
}

// OnEnd 在模型调用成功结束时触发。
// 计算耗时并打印响应摘要和 Token 用量。
func (c *LoggingCallback) OnEnd(ctx context.Context, info *RunInfo, output *CallbackOutput) context.Context {
	if c.Verbose {
		startTime, _ := ctx.Value("start_time").(time.Time)
		duration := time.Since(startTime)

		log.Printf("[Callback] 模型调用完成")
		log.Printf("  耗时: %v", duration)
		if output.Message != nil {
			log.Printf("  响应: %s", truncate(output.Message.Content, 100))
		}
		if output.TokenUsage != nil {
			log.Printf("  Token: prompt=%d, completion=%d, total=%d",
				output.TokenUsage.PromptTokens,
				output.TokenUsage.CompletionTokens,
				output.TokenUsage.TotalTokens)
		}
	}
	return ctx
}

// OnError 在模型调用失败时触发。
// 不论 Verbose 是否开启都打印错误，因为错误信息始终值得关注。
func (c *LoggingCallback) OnError(ctx context.Context, info *RunInfo, err error) context.Context {
	log.Printf("[Callback] 模型调用错误: %v", err)
	return ctx
}
