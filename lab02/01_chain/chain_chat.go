package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// playerInfoRequest 定义工具需要的入参。工具函数要求入参为结构体，便于 JSON schema 自动推导和校验。
type playerInfoRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// playerInfoResponse 定义查询用户篮球信息的出参。字段标记 json 标签确保工具返回的 schema 与模型理解一致。
type playerInfoResponse struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`         // 位置：后卫/锋线/中锋/教练/爱好者，模型根据此字段做位置建议
	HeightCM    int    `json:"height_cm"`    // 身高（cm），用于评估适合的场上位置和打法
	WeightKG    int    `json:"weight_kg"`    // 体重（kg），与身高结合判断体型优势
	PlayStyle   string `json:"play_style"`   // 打球风格描述，模型据此匹配合适的训练方案
	WeeklyHours int    `json:"weekly_hours"` // 每周训练时长，用于制定切合实际的训练计划
}

func main() {
	ctx := context.Background()

	// 创建 Chain 编排示例：展示如何用串联方式组织 "模板->模型->工具->模型" 的多步推理流程。

	// 第一步：定义 ChatTemplate，作为第一轮对话的 system prompt。ChatTemplate 支持占位符变量，
	// 运行时自动替换，可以动态拼接不同用户的会话历史。
	systemPrompt := `你是一名篮球教练与比赛分析师。你需要结合用户的基本信息与训练习惯，
使用 player_info 工具补全信息，然后给出适合他的训练计划/位置建议/一套简单战术建议。
注意：邮箱必须出现，用于查询信息。`

	chatTpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage(systemPrompt),
		schema.MessagesPlaceholder("histories", true),
		schema.UserMessage("{user_query}"),
	)

	// 第二步：定义第二轮对话使用的推荐模板。工具返回结构化信息后，用这个模板引导模型生成最终建议。
	// 将模板与业务逻辑（工具调用）分离，便于独立维护和调整输出格式。
	chatTemplate := `
你是一名篮球教练与比赛分析师。请结合工具返回的用户信息，为用户输出建议，要求具体、可执行。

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

### C. 输出规则
1) 先总结用户画像（身高体重、风格、每周训练时长）
2) 给出建议位置与核心技能树（3-5个技能）
3) 输出一周训练计划（按天、每次45-90分钟）
4) 给一套战术建议 + 业余局实战注意事项（3条）

`

	// 第三步：创建 DeepSeek ChatModel 实例。提前检查环境变量是否设置，避免运行时因空 Key 报错难以排查。
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		log.Fatal("缺少环境变量 DEEPSEEK_API_KEY")
	}

	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),      // 从环境变量读取 Key，防止硬编码导致密钥泄露
		Model:   "deepseek-v4-flash",                // 显式指定模型名，避免依赖服务端默认值导致行为不一致
		BaseURL: "https://ai-chat.uimpcloud.com/v1", // 自定义 API 地址，方便切换服务商或使用代理环境
	})
	if err != nil {
		log.Fatalf("创建 DeepSeek ChatModel 失败: %v", err)
	}

	// 第四步：创建工具 player_info。使用 utils.NewTool 将 Go 函数包装为 LLM 可调用的 Tool，
	// 模型通过 tool_calls 调用它来获取外部数据，扩展 LLM 的知识边界。
	playerInfoTool := utils.NewTool(
		&schema.ToolInfo{
			Name: "player_info",
			Desc: "根据用户的姓名和邮箱，查询用户的篮球相关信息（位置倾向、身体数据、打球习惯等）",
			ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
				"name": {
					Type: "string",
					Desc: "用户姓名",
				},
				"email": {
					Type: "string",
					Desc: "用户邮箱",
				},
			}),
		},
		// mock 实现方式：此处用固定返回值模拟真实数据库查询。实际开发中应替换为 RPC/DB 调用。
		func(ctx context.Context, input *playerInfoRequest) (output *playerInfoResponse, err error) {
			// demo：按邮箱域名/名字随便 mock，一般你会改成查数据库/服务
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

	// 第五步：将工具信息注册到模型。BindTools 告诉模型"你可以调用这些工具"，
	// 模型在需要外部数据时会生成 tool_calls，而非凭空编造回复。
	info, err := playerInfoTool.Info(ctx)
	if err != nil {
		panic(err)
	}
	if err := chatModel.BindTools([]*schema.ToolInfo{info}); err != nil {
		panic(err)
	}

	// 第六步：创建 ToolsNode 节点，负责接收模型输出的 tool_calls、执行工具、并将结果传回流水线。
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{playerInfoTool},
	})
	if err != nil {
		panic(err)
	}

	// 第七步：定义 Lambda 节点，将 ToolsNode 输出的 []*schema.Message 转为 user Message。
	// 原因是第二轮 ChatModel 无法消费 role=tool 的消息（部分 API 报 400），
	// 需要将工具结果"伪装"成 user 消息才能正常输入第二轮模型。
	toolToTextOps := func(
		ctx context.Context,
		input *schema.StreamReader[[]*schema.Message],
	) (output *schema.StreamReader[*schema.Message], err error) {
		return schema.StreamReaderWithConvert(input, func(msgs []*schema.Message) (*schema.Message, error) {
			// 从 ToolsNode 输出中过滤 role=tool 的消息内容。ToolsNode 可能输出多种角色，只提取工具返回的数据部分。
			var toolContents []string
			for _, m := range msgs {
				if m == nil {
					continue
				}
				if m.Role == "tool" {
					toolContents = append(toolContents, m.Content)
				}
			}

			// 兜底占位文本，避免模型收到空消息产生异常行为
			text := "工具未返回有效信息。"
			if len(toolContents) > 0 {
				// 多个工具结果逐条拼接，保证信息完整
				text = "工具返回的用户信息如下：\n" + "- " + toolContents[0]
				for i := 1; i < len(toolContents); i++ {
					text += "\n- " + toolContents[i]
				}
			}

			// 返回 user 角色而非 tool 角色，后续节点才能正确处理
			return schema.UserMessage(text), nil
		}), nil
	}
	lambdaToolToText := compose.TransformableLambda[[]*schema.Message, *schema.Message](toolToTextOps)

	// 第八步：将工具结果与推荐模板合并为第二轮模型的输入。结构：system(模板规则 + 方案库) + user(工具返回的用户数据)，信息分层清晰。
	promptTransformOps := func(
		ctx context.Context,
		input *schema.StreamReader[*schema.Message],
	) (output *schema.StreamReader[[]*schema.Message], err error) {
		return schema.StreamReaderWithConvert(input, func(m *schema.Message) ([]*schema.Message, error) {
			out := make([]*schema.Message, 0, 2)
			out = append(out, schema.SystemMessage(chatTemplate))
			out = append(out, m)
			return out, nil
		}), nil
	}
	lambdaPrompt := compose.TransformableLambda[*schema.Message, []*schema.Message](promptTransformOps)

	// 第九步：Chain 编排，将所有节点串联成一条流水线。执行顺序：模板替换 -> 第一轮推理 -> 工具调用 -> 结果转换 -> 模板拼接 -> 第二轮推理。
	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendChatTemplate(chatTpl).
		AppendChatModel(chatModel).
		AppendToolsNode(toolsNode).
		AppendLambda(lambdaToolToText).
		AppendLambda(lambdaPrompt).
		AppendChatModel(chatModel)

	// 编译 Chain，内部做拓扑验证和类型检查，确保上下游类型匹配。
	runnable, err := chain.Compile(ctx)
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

	// 可选输出 Token 用量，便于成本评估和对比调优
	if output.ResponseMeta != nil && output.ResponseMeta.Usage != nil {
		println("\nToken 使用统计:")
		println("  输入 Token:", int(output.ResponseMeta.Usage.PromptTokens))
		println("  输出 Token:", int(output.ResponseMeta.Usage.CompletionTokens))
		println("  总计 Token:", int(output.ResponseMeta.Usage.TotalTokens))
	}
}
