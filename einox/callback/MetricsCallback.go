package callback

import (
	"context"
	"fmt"
	"time"
)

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
