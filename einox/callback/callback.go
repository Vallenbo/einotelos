// Package callback 提供 Eino 框架的回调处理器。
// 回调是 Eino 的观察者模式实现：在模型调用生命周期的关键节点（开始、结束、出错）触发。
// 本包实现了三个典型的回调用途：日志记录、指标收集、流式数据收集。
package callback

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/cloudwego/eino/schema"
)

// CallbackInput 回调输入：模型调用收到的消息列表。
type CallbackInput struct {
	Messages []*schema.Message
}

// CallbackOutput 回调输出：模型调用的结果。
type CallbackOutput struct {
	Message    *schema.Message
	TokenUsage *schema.TokenUsage
}

// RunInfo 当前运行的信息，回调中用来说明是哪个组件触发了事件。
type RunInfo struct {
	Name string
}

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

// MetricsCallback 指标收集回调：统计调用次数、Token 用量、延迟等。
// 适合接入 Prometheus 等监控系统前的轻量替代方案。
type MetricsCallback struct {
	TotalCalls     int
	TotalTokens    int
	TotalLatencyMs int64
	SuccessCount   int
	ErrorCount     int
}

func (c *MetricsCallback) OnStart(ctx context.Context, info *RunInfo, input *CallbackInput) context.Context {
	c.TotalCalls++
	return context.WithValue(ctx, "metrics_start", time.Now())
}

func (c *MetricsCallback) OnEnd(ctx context.Context, info *RunInfo, output *CallbackOutput) context.Context {
	c.SuccessCount++
	if startTime, ok := ctx.Value("metrics_start").(time.Time); ok {
		c.TotalLatencyMs += time.Since(startTime).Milliseconds()
	}
	if output.TokenUsage != nil {
		c.TotalTokens += output.TokenUsage.TotalTokens
	}
	return ctx
}

func (c *MetricsCallback) OnError(ctx context.Context, info *RunInfo, err error) context.Context {
	c.ErrorCount++
	return ctx
}

// Report 生成可读的统计报告。
func (c *MetricsCallback) Report() string {
	avgLatency := float64(0)
	if c.TotalCalls > 0 {
		avgLatency = float64(c.TotalLatencyMs) / float64(c.TotalCalls)
	}
	return fmt.Sprintf(
		"调用统计:\n  总调用: %d\n  成功: %d\n  失败: %d\n  总Token: %d\n  平均延迟: %.2fms",
		c.TotalCalls, c.SuccessCount, c.ErrorCount, c.TotalTokens, avgLatency,
	)
}

// NewModelCallbackHandler 创建日志回调的便捷函数。
func NewModelCallbackHandler(verbose bool) *LoggingCallback {
	return &LoggingCallback{Verbose: verbose}
}

// StreamCallback 流式回调：在流式接收每个 token 和完成时触发自定义函数。
// 典型用途：前端实时更新 UI、逐步展示推理过程。
type StreamCallback struct {
	OnChunk func(content string)     // 每当收到一个 token 时调用
	OnDone  func(fullContent string) // 流结束时调用，传入完整内容
}

// CollectStream 遍历流式响应，支持逐 token 回调和完整内容返回。
// 为什么返回 fullContent 而非让用户自己拼接：
// 避免每个调用方都重复写字符串拼接逻辑，也方便统一处理流中断。
func CollectStream(stream *schema.StreamReader[*schema.Message], cb *StreamCallback) (string, error) {
	var fullContent string

	for {
		chunk, err := stream.Recv()
		if err != nil {
			break
		}
		if chunk != nil && chunk.Content != "" {
			fullContent += chunk.Content
			if cb != nil && cb.OnChunk != nil {
				cb.OnChunk(chunk.Content)
			}
		}
	}

	if cb != nil && cb.OnDone != nil {
		cb.OnDone(fullContent)
	}

	return fullContent, nil
}

// truncate 截断长文本，用于日志输出避免被刷屏。
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
