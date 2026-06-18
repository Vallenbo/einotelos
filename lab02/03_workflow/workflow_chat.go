package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// playerInfoRequest 定义工具入参。工具函数需要结构体方便 JSON schema 自动推导参数格式。
type playerInfoRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// playerInfoResponse 定义查询用户篮球信息的出参。json 标签确保 schema 与字段名一致。
type playerInfoResponse struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`         // 位置：后卫/锋线/中锋/教练/爱好者，模型据此做位置建议
	HeightCM    int    `json:"height_cm"`    // 身高（cm），用于评估适合的场上位置
	WeightKG    int    `json:"weight_kg"`    // 体重（kg），与身高结合判断体型优势
	PlayStyle   string `json:"play_style"`   // 打球风格，模型据此匹配合适的训练方案
	WeeklyHours int    `json:"weekly_hours"` // 每周训练时长，用于制定切合实际的训练计划
}

func main() {
	ctx := context.Background()

	// 创建 Workflow 编排。Workflow 是 Graph 的简化版，强制从 START 到 END 的线性执行，适合串行多步推理。
	wf := compose.NewWorkflow[map[string]any, *schema.Message]()

	// 第一步：定义系统提示词模板。Workflow 中各节点按添加顺序自动连接，无需手动声明边。
	systemPrompt := `你是一名篮球教练与比赛分析师。你需要结合用户的基本信息与训练习惯，
使用 player_info API 补全用户画像，然后给出：位置建议、核心技能树、一周训练计划、以及一套简单战术建议。
注意：邮箱必须出现，用于查询信息。`

	chatTpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage(systemPrompt),
		schema.MessagesPlaceholder("histories", true),
		schema.UserMessage("{user_query}"),
	)

	// 第二步：定义第二轮使用的推荐模板。工具返回结构化信息后，用这个模板引导模型生成最终建议。
	chatTemplate := `
你是一名篮球教练与比赛分析师。请结合“工具返回的用户信息”，为用户输出建议，要求具体、可执行。

--- 训练资源（可选方案库）---

### A. 训练方向库（按位置/风格）
**1. 后卫（控运与节奏）**
- 核心：运球对抗、挡拆阅读、急停跳投、突破分球
- 训练：左右手变向组合、弱侧手终结、1v1 变速

**2. 锋线（持球终结与防守）**
- 核心：三威胁、低位脚步、协防轮转、错位单打
- 训练：三分接投+一运、背身转身、closeout 防守

**3. 内线（篮下统治与护框）**
- 核心：卡位、顺下吃饼、护框、二次进攻
- 训练：对抗上篮、掩护质量、篮板站位

### B. 一套简单战术（适合大多数业余队）
- **高位挡拆（P&R）**：持球人借掩护突破/投篮/分球，弱侧埋伏投手
- **Spain P&R（简化版）**：挡拆后再给顺下人做背掩护，制造错位/空切
- **5-out（五外）**：拉开空间，强弱侧转移球，靠突破分球创造空位三分

### C. 输出格式要求
1) 先总结用户画像（身高体重、风格、每周训练时长）
2) 给出建议位置与核心技能树（3-5个技能）
3) 输出一周训练计划（按天、每次45-90分钟）
4) 给一套战术建议 + 业余局实战注意事项（3条）
`

	// 第三步：创建 DeepSeek ChatModel。提前检查环境变量，避免空 Key 运行时错误。
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		log.Fatal("缺少环境变量 DEEPSEEK_API_KEY")
	}

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 DeepSeek ChatModel 失败: %v", err)
	}

	// 第四步：创建工具 player_info。用固定返回值模拟数据库查询，实际应替换为真实 RPC/DB 调用。
	playerInfoTool := utils.NewTool(
		&schema.ToolInfo{
			Name: "player_info",
			Desc: "根据用户的姓名和邮箱，查询用户的篮球相关信息（位置倾向、身体数据、打球习惯等）",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"name":  {Type: "string", Desc: "用户的姓名"},
				"email": {Type: "string", Desc: "用户的邮箱"},
			}),
		},
		func(ctx context.Context, input *playerInfoRequest) (*playerInfoResponse, error) {
			// demo：固定返回值模拟真实查询，实际应替换为 RPC/DB 调用
			return &playerInfoResponse{
				Name:        input.Name,
				Email:       input.Email,
				Role:        "锋线",
				HeightCM:    182,
				WeightKG:    78,
				PlayStyle:   "偏投射+无球空切，偶尔持球突破",
				WeeklyHours: 4,
			}, nil
		},
	)

	// 第五步：将工具注册到模型。BindTools 告诉模型可以调用 player_info 获取用户数据。
	info, err := playerInfoTool.Info(ctx)
	if err != nil {
		panic(err)
	}
	if err := chatModel.BindTools([]*schema.ToolInfo{info}); err != nil {
		panic(err)
	}

	// 第六步：创建 ToolsNode 节点，负责执行模型发出的 tool_calls 并返回结果。
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{playerInfoTool},
	})
	if err != nil {
		panic(err)
	}

	// 第七步：Lambda 节点，将 ToolsNode 输出的工具结果转为 user Message，避免 role=tool 导致第二轮模型调用报错。
	toolToTextOps := func(
		ctx context.Context,
		input *schema.StreamReader[[]*schema.Message],
	) (*schema.StreamReader[*schema.Message], error) {
		return schema.StreamReaderWithConvert(input, func(msgs []*schema.Message) (*schema.Message, error) {
			if len(msgs) == 0 {
				return nil, errors.New("no message")
			}

			// 将工具结果序列化为 JSON 文本，不依赖具体的 Role 字段名，提高跨版本兼容性。
			type lite struct {
				Content string `json:"content,omitempty"`
			}
			lites := make([]lite, 0, len(msgs))
			for _, m := range msgs {
				if m == nil {
					continue
				}
				lites = append(lites, lite{Content: m.Content})
			}

			b, _ := json.MarshalIndent(lites, "", "  ")
			text := "工具返回的用户信息（汇总）：\n" + string(b)

			// 关键：返回 user 角色消息而非 tool 角色，后续节点才能正确处理
			return schema.UserMessage(text), nil
		}), nil
	}
	lambdaToolToText := compose.TransformableLambda[[]*schema.Message, *schema.Message](toolToTextOps)

	// 第八步：Lambda 节点，将工具结果与推荐模板合并为第二轮模型输入：system(chatTemplate) + user(工具结果)。
	promptTransformOps := func(
		ctx context.Context,
		input *schema.StreamReader[*schema.Message],
	) (*schema.StreamReader[[]*schema.Message], error) {
		return schema.StreamReaderWithConvert(input, func(m *schema.Message) ([]*schema.Message, error) {
			if m == nil {
				return nil, errors.New("nil message")
			}
			out := make([]*schema.Message, 0, 2)
			out = append(out, schema.SystemMessage(chatTemplate))
			out = append(out, m)
			return out, nil
		}), nil
	}
	lambdaPrompt := compose.TransformableLambda[*schema.Message, []*schema.Message](promptTransformOps)

	// 第九步：添加节点到 Workflow。Workflow 自动按数据流方向连接节点，无需手动声明边。
	wf.AddChatTemplateNode("prompt", chatTpl).AddInput(compose.START)
	wf.AddChatModelNode("chat", chatModel).AddInput("prompt")
	wf.AddToolsNode("tools", toolsNode).AddInput("chat")

	wf.AddLambdaNode("tool_to_text", lambdaToolToText).AddInput("tools")
	wf.AddLambdaNode("prompt_transform", lambdaPrompt).AddInput("tool_to_text")
	wf.AddChatModelNode("chat_recommend", chatModel).AddInput("prompt_transform")
	wf.End().AddInput("chat_recommend")

	// 编译 Workflow，内部做拓扑验证和类型检查。
	runnable, err := wf.Compile(ctx)
	if err != nil {
		panic(err)
	}

	output, err := runnable.Invoke(ctx, map[string]any{
		"histories":  []*schema.Message{},
		"user_query": "我叫 morning, 邮箱是 lumworn@gmail.com。我的目标是提升实战表现，帮我制定训练计划并推荐适合的位置和打法。",
	})
	if err != nil {
		panic(err)
	}

	println("=====================思考内容====================")
	if output.ReasoningContent != "" {
		println(output.ReasoningContent)
	}
	println("=========================================")
	if output.Content != "" {
		println(output.Content)
	}
}
