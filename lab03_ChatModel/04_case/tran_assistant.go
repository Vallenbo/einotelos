package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/schema"
)

// Translator 基于 Deepseek 的翻译助手。封装 ChatModel 调用，对外提供简洁的 Translate 接口。
// 设计为结构体而非直接调函数，方便后续扩展（如注入日志、统计、缓存等中间件）。
type Translator struct {
	chatModel *deepseek.ChatModel
}

// TranslatorConfig 翻译器配置。使用结构体聚合配置项，避免函数参数过多且支持零值默认值。
type TranslatorConfig struct {
	APIKey  string
	Model   string
	BaseURL string
	Timeout time.Duration
	Retries int
}

// NewTranslator 创建一个新的翻译器实例。在构造函数中对配置做校验和默认值补全，避免后续每个方法都重复检查。
func NewTranslator(cfg TranslatorConfig) (*Translator, error) {
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("missing api key")
	}
	if cfg.Model == "" {
		cfg.Model = "deepseek-chat"
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.deepseek.com"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	if cfg.Retries < 0 {
		cfg.Retries = 0
	}

	// 创建模型时用 Background 上下文，真正的超时控制在 Translate 函数中通过 WithTimeout 实现，
	// 这样构造函数不需要关心调用方的上下文生命周期。
	chatModel, err := deepseek.NewChatModel(context.Background(), &deepseek.ChatModelConfig{
		APIKey:  cfg.APIKey,
		Model:   cfg.Model,
		BaseURL: cfg.BaseURL,
	})
	if err != nil {
		return nil, err
	}

	return &Translator{chatModel: chatModel}, nil
}

// Translate 翻译文本到目标语言。在 Translate 方法内创建子 context 进行超时控制，
// 避免上层 context 无限等待；同时用 TrimSpace 预处理输入，降低因空白字符导致 API 调用浪费。
func (t *Translator) Translate(ctx context.Context, text, targetLang string) (string, error) {
	text = strings.TrimSpace(text)
	targetLang = strings.TrimSpace(targetLang)
	if text == "" {
		return "", errors.New("empty text")
	}
	if targetLang == "" {
		return "", errors.New("empty target language")
	}

	// 在子 context 上设置超时，防止网络抖动或模型响应过慢导致调用方长时间阻塞。
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 使用严格的 system prompt 限制输出格式：只输出译文、保留格式、不加解释。
	// 目标语言通过 Sprintf 动态注入 prompt，保持提示词的通用性和可复用性。
	system := fmt.Sprintf(
		"你是一个专业翻译引擎。将用户输入翻译成%s。"+
			"要求：只输出译文，不要解释；保留原有换行与列表格式；不要添加引号；不要输出多余内容。",
		targetLang,
	)

	messages := []*schema.Message{
		schema.SystemMessage(system),
		schema.UserMessage(text),
	}

	// 简单重试机制，应对网络抖动或 429 限流。外层循环最多尝试 3 次。
	// 使用指数退避方式 sleep，避免重试高峰加重服务端压力。
	var lastErr error
	for attempt := 0; attempt <= 2; attempt++ {
		resp, err := t.chatModel.Generate(ctx, messages)
		if err == nil {
			return strings.TrimSpace(resp.Content), nil
		}
		lastErr = err

		// 如果上下文已超时或被取消，说明调用方已不等待结果，不再重试。
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(ctx.Err(), context.Canceled) {
			break
		}

		// 退避：每次重试等待 (attempt+1)*300ms，避免短时间内连续请求。
		time.Sleep(time.Duration(attempt+1) * 300 * time.Millisecond)
	}
	return "", lastErr
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	translator, err := NewTranslator(TranslatorConfig{
		APIKey:  apiKey,
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
		Timeout: 30 * time.Second,
		Retries: 2,
	})
	if err != nil {
		log.Fatalf("创建翻译器失败: %v", err)
	}

	tests := []struct {
		content string
		target  string
	}{
		{"Hello, how are you?", "中文"},
		{"Eino 是一个强大的 AI 开发框架", "English"},
		{"Les roses sont rouges", "中文"},
		{"- item1\n- item2\n", "中文"},
	}

	for _, item := range tests {
		result, err := translator.Translate(context.Background(), item.content, item.target)
		if err != nil {
			log.Printf("翻译失败: %v", err)
			continue
		}
		fmt.Printf("原文: %s\n翻译: %s\n\n", item.content, result)
	}
}
