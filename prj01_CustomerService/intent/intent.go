package intent

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/schema"

	"github.com/NuyoahCh/einotelos/prj01_CustomerService/llm"
)

type IntentClassifier struct {
	chatModel *llm.ChatModel
}

func NewIntentClassifier(model *llm.ChatModel) *IntentClassifier {
	return &IntentClassifier{chatModel: model}
}

func (c *IntentClassifier) Classify(ctx context.Context, query string) (string, error) {
	prompt := `你是一个意图分类器。请分析用户的输入，判断其意图属于以下哪一类：

1. faq - 用户咨询商品信息、退换货政策、物流时效、支付方式等常见问题
2. order_query - 用户想查询订单状态、物流进度、订单详情
3. create_ticket - 用户要求创建工单、投诉、反馈问题、申请售后
4. general - 无法归入以上三类的通用对话或日常问候

请只返回以下四个标签之一：faq、order_query、create_ticket、general
不要返回任何其他内容。`

	resp, err := c.chatModel.Generate(ctx, []*schema.Message{
		schema.SystemMessage(prompt),
		schema.UserMessage(query),
	})
	if err != nil {
		return "", fmt.Errorf("意图分类 LLM 调用失败: %w", err)
	}

	label := strings.TrimSpace(strings.ToLower(resp.Content))
	validIntents := map[string]bool{
		"faq":           true,
		"order_query":   true,
		"create_ticket": true,
		"general":       true,
	}

	if validIntents[label] {
		return label, nil
	}

	for k := range validIntents {
		if strings.Contains(label, k) {
			return k, nil
		}
	}

	return "general", nil
}
