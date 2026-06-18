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

// playerInfoRequest 定义工具入参。工具函数需要结构体以便 JSON schema 自动推导参数格式。
type playerInfoRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// playerInfoResponse 定义查询用户篮球信息的出参。字段 json 标签确保 schema 与实际字段名一致，避免模型误解。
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
	// 创建 Graph 编排，展示如何用有向无环图替代 Chain 来组织更灵活的多步推理流程。
	g := compose.NewGraph[map[string]any, *schema.Message]()

	// 第一步：定义 ChatTemplate 节点。Graph 中各节点独立，可复用、可分别调试。
	chatTpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage(systemPrompt),
		schema.MessagesPlaceholder("histories", true),
		schema.UserMessage("{user_query}"),
	)

	// 第二步：推荐模板定义在 chatTemplate.go 中，作为第二轮 system prompt。

	// 第三步：创建 DeepSeek ChatModel。先检查环境变量，避免运行时因空 Key 报错。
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

	// 第四步：创建工具 player_info。工具函数接收结构体参数，由 LLM 通过 tool_calls 触发。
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
			// demo：固定返回值模拟真实数据库查询，实际开发应替换为 RPC/DB 调用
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

	// 第五步：将工具注册到模型，告诉模型可以调用 player_info 获取数据。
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

	// 第七步：Lambda 节点，将 ToolsNode 输出的工具结果转换为普通 user 文本。
	// 如果不做此转换，第二轮 ChatModel 调用会收到 role=tool 的消息，部分 API 报 400。
	extractToolOps := func(ctx context.Context, input *schema.StreamReader[[]*schema.Message]) (*schema.StreamReader[*schema.Message], error) {
		return schema.StreamReaderWithConvert(input, func(msgs []*schema.Message) (*schema.Message, error) {
			if len(msgs) == 0 {
				return nil, errors.New("no messages from tools node")
			}

			// 保守策略：将 ToolsNode 输出的所有消息序列化为 JSON 文本，避免依赖 Role 字段名，提高跨版本兼容性。
			type msgLite struct {
				Role    string `json:"role,omitempty"`
				Content string `json:"content,omitempty"`
			}
			lites := make([]msgLite, 0, len(msgs))
			for _, m := range msgs {
				if m == nil {
					continue
				}
				lites = append(lites, msgLite{
					Role:    string(m.Role),
					Content: m.Content,
				})
			}
			b, _ := json.MarshalIndent(lites, "", "  ")

			text := "工具执行完成，返回信息如下（结构化摘要）：\n" + string(b)
			return schema.UserMessage(text), nil
		}), nil
	}
	extractToolLambda := compose.TransformableLambda[[]*schema.Message, *schema.Message](extractToolOps)

	// 第八步：Lambda 节点，将工具结果与推荐模板合并为第二轮模型输入：system(chatTemplate) + user(工具结果文本)。
	buildPromptOps := func(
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
	buildPromptLambda := compose.TransformableLambda[*schema.Message, []*schema.Message](buildPromptOps)

	// 第九步：Graph 编排。与 Chain 不同，Graph 用节点加边的方式显式定义执行拓扑，支持更灵活的并行和分支持逻辑。
	const (
		promptNodeKey        = "prompt"
		chatNodeKey          = "chat"
		toolsNodeKey         = "tools"
		extractNodeKey       = "extract_tool_result"
		lambdaPromptNodeKey  = "build_recommend_prompt"
		recommendChatNodeKey = "chat_recommend"
	)

	// 注册节点和边。AddEdge 定义数据流方向，编译时 Graph 会做拓扑排序和类型检查。
	_ = g.AddChatTemplateNode(promptNodeKey, chatTpl)
	_ = g.AddChatModelNode(chatNodeKey, chatModel)
	_ = g.AddToolsNode(toolsNodeKey, toolsNode)
	_ = g.AddLambdaNode(extractNodeKey, extractToolLambda)
	_ = g.AddLambdaNode(lambdaPromptNodeKey, buildPromptLambda)
	_ = g.AddChatModelNode(recommendChatNodeKey, chatModel)

	_ = g.AddEdge(compose.START, promptNodeKey)
	_ = g.AddEdge(promptNodeKey, chatNodeKey)
	_ = g.AddEdge(chatNodeKey, toolsNodeKey)
	_ = g.AddEdge(toolsNodeKey, extractNodeKey)
	_ = g.AddEdge(extractNodeKey, lambdaPromptNodeKey)
	_ = g.AddEdge(lambdaPromptNodeKey, recommendChatNodeKey)
	_ = g.AddEdge(recommendChatNodeKey, compose.END)

	// 编译 Graph，内部做拓扑排序确保 DAG 无环，同时验证上下游类型匹配。
	runnable, err := g.Compile(ctx)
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
