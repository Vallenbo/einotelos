package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"
)

type CallbackInput struct {
	Model    string
	Messages []*schema.Message
	Extra    map[string]any
}

type CallbackOutput struct {
	Message *schema.Message
	Usage   *schema.TokenUsage
	Extra   map[string]any
}

type ChatCallback interface {
	OnStart(ctx context.Context, in CallbackInput)
	OnEnd(ctx context.Context, out CallbackOutput, err error)
}

type LoggingCallback struct{}

func (LoggingCallback) OnStart(ctx context.Context, in CallbackInput) {
	fmt.Println("== [callback] start ==")
	fmt.Println("model:", in.Model)
	for i, m := range in.Messages {
		fmt.Printf("  [%d] role=%s content=%q\n", i, m.Role, m.Content)
	}
	if len(in.Extra) > 0 {
		fmt.Println("extra:", in.Extra)
	}
}

func (LoggingCallback) OnEnd(ctx context.Context, out CallbackOutput, err error) {
	fmt.Println("== [callback] end ==")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	if out.Message != nil {
		fmt.Println("assistant:", out.Message.Content)
	}
	if out.Usage != nil {
		fmt.Printf("usage: prompt=%d completion=%d total=%d\n",
			out.Usage.PromptTokens, out.Usage.CompletionTokens, out.Usage.TotalTokens)
	}
	if len(out.Extra) > 0 {
		fmt.Println("extra:", out.Extra)
	}
}
