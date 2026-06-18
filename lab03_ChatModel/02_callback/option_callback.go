package main

import (
	"context"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

var errNilImplOpts = errors.New("nil impl options")

type WrappedChatModel struct {
	inner     *deepseek.ChatModel
	modelName string
	callbacks []ChatCallback
}

func NewWrappedDeepSeek(apiKey string, callbacks ...ChatCallback) (*WrappedChatModel, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, errors.New("missing DEEPSEEK_API_KEY")
	}
	inner, err := deepseek.NewChatModel(context.Background(), &deepseek.ChatModelConfig{
		APIKey:  apiKey,
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		return nil, err
	}
	return &WrappedChatModel{
		inner:     inner,
		modelName: "deepseek-chat",
		callbacks: callbacks,
	}, nil
}

func (m *WrappedChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	impl := &MyChatModelOptions{Options: &model.Options{}}
	if err := applyMyOptions(impl, opts...); err != nil {
		return nil, err
	}

	callCtx := ctx
	cancel := func() {}
	if impl.Timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, impl.Timeout)
	}
	defer cancel()

	in := CallbackInput{
		Model:    m.modelName,
		Messages: messages,
		Extra: map[string]any{
			"retry_count": impl.RetryCount,
			"timeout":     impl.Timeout.String(),
		},
	}
	for _, cb := range m.callbacks {
		cb.OnStart(callCtx, in)
	}

	var (
		resp    *schema.Message
		usage   *schema.TokenUsage
		lastErr error
	)
	start := time.Now()

	retries := impl.RetryCount
	if retries < 0 {
		retries = 0
	}

	for attempt := 0; attempt <= retries; attempt++ {
		r, err := m.inner.Generate(callCtx, messages)
		if err == nil {
			resp = r
			if r != nil && r.ResponseMeta != nil && r.ResponseMeta.Usage != nil {
				usage = r.ResponseMeta.Usage
			}
			lastErr = nil
			break
		}
		lastErr = err

		if errors.Is(callCtx.Err(), context.DeadlineExceeded) || errors.Is(callCtx.Err(), context.Canceled) {
			break
		}
		time.Sleep(time.Duration(attempt+1) * 250 * time.Millisecond)
	}

	out := CallbackOutput{
		Message: resp,
		Usage:   usage,
		Extra: map[string]any{
			"latency_ms": time.Since(start).Milliseconds(),
		},
	}
	for _, cb := range m.callbacks {
		cb.OnEnd(callCtx, out, lastErr)
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return resp, nil
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	w, err := NewWrappedDeepSeek(apiKey, LoggingCallback{})
	if err != nil {
		log.Fatal(err)
	}

	msgs := []*schema.Message{
		schema.SystemMessage("你是一个简洁、专业的篮球教练。"),
		schema.UserMessage("我每周打球2次，想提升运球和终结，请给我一周训练计划。"),
	}

	_, err = w.Generate(context.Background(), msgs,
		WithRetryCount(2),
		WithTimeout(12*time.Second),
	)
	if err != nil {
		log.Fatal("generate failed:", err)
	}
}
