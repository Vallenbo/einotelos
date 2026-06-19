// Package callback 提供 Eino 框架的回调处理器。
// 回调是 Eino 的观察者模式实现：在模型调用生命周期的关键节点（开始、结束、出错）触发。
// 本包实现了三个典型的回调用途：日志记录、指标收集、流式数据收集。
package callback

import (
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
