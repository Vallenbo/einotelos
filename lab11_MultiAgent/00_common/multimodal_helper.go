package common

import "github.com/cloudwego/eino/schema"

// NewTextPart 创建文本类型的消息片段，是多模态消息中最基础的部分。
// 封装 Eino 的 MessageInputPart 构造，避免调用方直接操作内部类型。
func NewTextPart(text string) schema.MessageInputPart {
	return schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeText,
		Text: text,
	}
}

// NewImageURLPart 创建图像类型的消息片段，通过 URL 引用远程图像。
// 选择 URL 方式而非 Base64，是因为对于大图或批量图片，URL 方式可显著减小请求体积。
func NewImageURLPart(imageURL string) schema.MessageInputPart {
	return schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeImageURL,
		Image: &schema.MessageInputImage{
			MessagePartCommon: schema.MessagePartCommon{
				URL: &imageURL,
			},
		},
	}
}

// NewImageBase64Part 创建 Base64 编码的图像消息片段，适用于本地文件或不便公开访问的图像。
// Base64 方式会增加消息体积约 33%，但在无法提供公网 URL 时是必要方案。
func NewImageBase64Part(base64Data, mimeType string) schema.MessageInputPart {
	return schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeImageURL,
		Image: &schema.MessageInputImage{
			MessagePartCommon: schema.MessagePartCommon{
				Base64Data: &base64Data,
				MIMEType:   mimeType,
			},
		},
	}
}
