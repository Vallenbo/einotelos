package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/deepseek"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// AgentMemory 演示 Agent 的四种记忆管理策略。
// 记忆是 Agent "有状态"的基础——没有记忆的 Agent 每轮对话都是"初次见面"，
// 无法提供个性化、连贯的交互体验。
func main() {
	ctx := context.Background()

	// 创建 ChatModel 实例：记忆管理不依赖特定模型能力，任何 ChatModel 都可配合记忆使用。
	chatModel, err := deepseek.NewChatModel(ctx, &deepseek.ChatModelConfig{
		APIKey:  os.Getenv("DEEPSEEK_API_KEY"),
		Model:   "deepseek-v4-flash",
		BaseURL: "https://ai-chat.uimpcloud.com/v1",
	})
	if err != nil {
		log.Fatalf("创建 ChatModel 实例失败: %v", err)
	}

	// 示例 1：短期记忆——通过消息列表保留对话历史，实现上下文感知。
	// 短期记忆的核心机制是 append-only 消息列表，每轮对话追加用户消息和 AI 回复。
	fmt.Println("=== 示例 1: 短期记忆（对话历史）===")
	demonstrateShortTermMemory(ctx, chatModel)

	// 示例 2：长期记忆——将记忆持久化到外部存储，跨会话复用。
	// 长期记忆解决了"用户关闭浏览器后一切消失"的问题，是实现个性化体验的关键。
	fmt.Println("\n=== 示例 2: 长期记忆（持久化存储）===")
	demonstrateLongTermMemory(ctx, chatModel)

	// 示例 3：语义记忆——将知识编码为向量，基于语义相似度检索。
	// 区别于对话历史的"顺序检索"，语义记忆允许 Agent 在海量知识中找到最相关的内容。
	fmt.Println("\n=== 示例 3: 语义记忆（向量检索）===")
	demonstrateSemanticMemory(ctx, chatModel)

	// 示例 4：工作记忆——跟踪多步骤任务中的中间状态和临时变量。
	// 工作记忆类似于 CPU 的寄存器，用于存储"正在进行的任务"的上下文。
	fmt.Println("\n=== 示例 4: 工作记忆（任务上下文）===")
	demonstrateWorkingMemory(ctx, chatModel)
}

// demonstrateShortTermMemory 通过连续的"自我介绍"式对话展示短期记忆的效果。
// Agent 在后续轮次中能回忆起用户在前几轮提到的姓名、爱好、生日等信息。
func demonstrateShortTermMemory(ctx context.Context, chatModel model.ChatModel) {
	// 创建带短期记忆的 Agent，maxHistory=10 表示最多保留 10 条消息。
	// 设置上限是为了控制 context window 大小，防止无限增长导致 token 超限。
	agent := NewMemoryAgent(chatModel, 10) // 保留最近 10 条消息

	// 多轮对话
	conversations := []string{
		"你好，我叫张三。",
		"我喜欢打篮球。",
		"我的生日是 5 月 20 日。",
		"我最喜欢的球队是湖人队。",
		"请告诉我，我叫什么名字？",
		"我喜欢什么运动？",
		"我的生日是什么时候？",
	}

	for i, userInput := range conversations {
		fmt.Printf("\n轮次 %d:\n", i+1)
		fmt.Printf("用户: %s\n", userInput)

		response, err := agent.Chat(ctx, userInput)
		if err != nil {
			log.Printf("对话失败: %v", err)
			continue
		}

		fmt.Printf("Agent: %s\n", response)
	}
}

// demonstrateLongTermMemory 展示记忆的持久化和跨会话复用。
// 核心思路：MemoryStorage 作为外部存储层，Agent 的 SaveMemory/LoadMemory 对接它。
func demonstrateLongTermMemory(ctx context.Context, chatModel model.ChatModel) {
	// 创建两个独立的 Agent 实例（第一次会话和第二次会话），
	// 它们共享同一个 MemoryStorage，从而模拟"用户隔天回来继续聊天"的场景。
	storage := NewMemoryStorage()
	agent := NewPersistentMemoryAgent(chatModel, storage)

	// 第一次会话
	fmt.Println("\n--- 第一次会话 ---")
	agent.Chat(ctx, "我的项目名称是 EinoTelos，这是一个 LLM 教学项目。")
	agent.Chat(ctx, "项目使用 Go 语言开发。")
	agent.Chat(ctx, "项目的主要目标是帮助开发者学习 Eino 框架。")

	// 保存记忆
	agent.SaveMemory("user_001")

	// 模拟新会话（加载之前的记忆）
	fmt.Println("\n--- 第二次会话（加载记忆）---")
	newAgent := NewPersistentMemoryAgent(chatModel, storage)
	newAgent.LoadMemory("user_001")

	response, _ := newAgent.Chat(ctx, "我的项目叫什么名字？使用什么语言开发？")
	fmt.Printf("Agent: %s\n", response)
}

// demonstrateSemanticMemory 演示基于知识的语义记忆——Agent 记住的是"知识"而非"对话"。
// 这种方式适合 FAQ、产品文档等需要精确知识检索的场景。
func demonstrateSemanticMemory(ctx context.Context, chatModel model.ChatModel) {
	// 创建语义记忆 Agent。当前实现将所有知识作为上下文全量发送，
	// 生产环境应接入向量数据库进行相似度检索，避免 context 过长。
	agent := NewSemanticMemoryAgent(chatModel)

	// 向知识库添加五条概念定义，模拟项目文档中的关键术语。
	// 语义记忆的优势在于：即便问题表述不同（"什么是 RAG" vs "检索增强怎么做"），
	// 只要语义相近就能命中。
	knowledge := []string{
		"Eino 是字节跳动开源的 LLM 应用开发框架。",
		"Go 是一种静态类型的编译型编程语言。",
		"RAG 是检索增强生成技术，结合了检索和生成。",
		"Agent 是能够自主决策和行动的智能体。",
		"向量数据库用于存储和检索高维向量数据。",
	}

	for _, k := range knowledge {
		agent.AddKnowledge(ctx, k)
	}

	// 用不同表述方式提问同一概念，验证语义匹配而非关键词匹配的效果。
	queries := []string{
		"什么是 Eino？",
		"告诉我关于 RAG 的信息。",
		"Go 语言有什么特点？",
	}

	for _, query := range queries {
		fmt.Printf("\n查询: %s\n", query)
		response, _ := agent.QueryWithMemory(ctx, query)
		fmt.Printf("回答: %s\n", response)
	}
}

// demonstrateWorkingMemory 演示 Agent 在任务执行过程中如何维护中间状态。
// 工作记忆的核心是 workingMemory map——存储每一步的计算结果供后续步骤引用。
func demonstrateWorkingMemory(ctx context.Context, chatModel model.ChatModel) {
	// 创建带工作记忆的 Agent。工作记忆以 map 形式存储每步结果，
	// key 为 step_N，value 为该步的 AI 回答。
	agent := NewWorkingMemoryAgent(chatModel)

	// 模拟四步计算任务：(10+5)*3-8。每步的结果都会被存储到 workingMemory 中，
	// 当前步骤可引用之前任意步骤的结果。
	fmt.Println("\n任务: 计算 (10 + 5) * 3 - 8")

	agent.Chat(ctx, "第一步：计算 10 + 5")
	agent.Chat(ctx, "第二步：将结果乘以 3")
	agent.Chat(ctx, "第三步：减去 8")
	agent.Chat(ctx, "最终结果是多少？")
}

// MemoryAgent 通过消息列表实现短期记忆，是所有记忆类型的基础。
type MemoryAgent struct {
	chatModel           model.ChatModel
	conversationHistory []*schema.Message
	maxHistory          int
}

// NewMemoryAgent 初始化系统消息作为对话起点。maxHistory 参数控制记忆窗口大小，
func NewMemoryAgent(chatModel model.ChatModel, maxHistory int) *MemoryAgent {
	return &MemoryAgent{
		chatModel: chatModel,
		conversationHistory: []*schema.Message{
			schema.SystemMessage("你是一个有记忆的助手，能够记住之前的对话内容。"),
		},
		maxHistory: maxHistory,
	}
}

// Chat 将用户输入追加到对话历史、调用模型、并将回复追加回历史。
// 这种"先追加输入→生成→再追加回复"的模式，确保历史始终包含完整的对话轮次。
func (a *MemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	// 在生成之前追加用户消息，让模型看到最新的输入。
	a.conversationHistory = append(a.conversationHistory, schema.UserMessage(userInput))

	// 截断历史：保留系统消息（索引 0）和最近的 maxHistory 条消息。
	// 不截断队头而截断中间，因为早期的系统消息和最新的对话上下文都不可丢失。
	if len(a.conversationHistory) > a.maxHistory+1 {
		// 保留系统消息和最近的消息
		a.conversationHistory = append(
			a.conversationHistory[:1],
			a.conversationHistory[len(a.conversationHistory)-a.maxHistory:]...,
		)
	}

	// 生成响应
	response, err := a.chatModel.Generate(ctx, a.conversationHistory)
	if err != nil {
		return "", err
	}

	// 添加 AI 响应到历史
	a.conversationHistory = append(a.conversationHistory, response)

	return response.Content, nil
}

// PersistentMemoryAgent 通过 MemoryStorage 将对话历史持久化，支持跨会话恢复。
type PersistentMemoryAgent struct {
	chatModel model.ChatModel
	storage   *MemoryStorage
	userID    string
	messages  []*schema.Message
}

// NewPersistentMemoryAgent 初始化时使用空的消息列表（仅系统提示）。
// 真正的历史通过 LoadMemory 从外部存储恢复，而非在构造函数中加载。
func NewPersistentMemoryAgent(chatModel model.ChatModel, storage *MemoryStorage) *PersistentMemoryAgent {
	return &PersistentMemoryAgent{
		chatModel: chatModel,
		storage:   storage,
		messages: []*schema.Message{
			schema.SystemMessage("你是一个助手，能够记住用户的信息和偏好。"),
		},
	}
}

// Chat 将用户输入追加到对话历史、调用模型、并将回复追加回历史。
// 这种"先追加输入→生成→再追加回复"的模式，确保历史始终包含完整的对话轮次。
func (a *PersistentMemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	a.messages = append(a.messages, schema.UserMessage(userInput))

	response, err := a.chatModel.Generate(ctx, a.messages)
	if err != nil {
		return "", err
	}

	a.messages = append(a.messages, response)
	return response.Content, nil
}

// SaveMemory 将当前对话历史序列化到外部存储，以 userID 为键。
// 设计上支持多用户隔离（不同 userID 对应不同的记忆空间）。
func (a *PersistentMemoryAgent) SaveMemory(userID string) {
	a.userID = userID
	a.storage.Save(userID, a.messages)
	fmt.Printf("\n记忆已保存（用户: %s）\n", userID)
}

// LoadMemory 从外部存储恢复指定用户的对话历史。
// 如果 userID 不存在，保持当前空历史状态——这等价于"新用户首次对话"。
func (a *PersistentMemoryAgent) LoadMemory(userID string) {
	a.userID = userID
	if messages, exists := a.storage.Load(userID); exists {
		a.messages = messages
		fmt.Printf("\n记忆已加载（用户: %s，共 %d 条消息）\n", userID, len(messages))
	}
}

// MemoryStorage 提供键值对形式的记忆持久化接口。
// 当前为内存实现，生产环境应替换为 Redis/SQLite 等持久化存储，并考虑数据过期策略。
type MemoryStorage struct {
	data map[string][]*schema.Message
}

// NewMemoryStorage 初始化内部的 map。map 的 value 是消息列表而非单个字符串，
// 因为记忆需要保留对话的结构化信息（角色、工具调用等）。
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string][]*schema.Message),
	}
}

// Save 将消息列表按 userID 存入 map。直接覆盖而非合并，
func (s *MemoryStorage) Save(userID string, messages []*schema.Message) {
	s.data[userID] = messages
}

// Load 按 userID 从 map 中读取消息列表。返回 bool 标识是否存在，
func (s *MemoryStorage) Load(userID string) ([]*schema.Message, bool) {
	messages, exists := s.data[userID]
	return messages, exists
}

// SemanticMemoryAgent 基于知识片段列表实现语义记忆。
// 当前将所有知识全量发给模型作为上下文，生产环境应使用向量检索做相似度 TOPK 筛选。
type SemanticMemoryAgent struct {
	chatModel     model.ChatModel
	knowledgeBase []string
}

// NewSemanticMemoryAgent 初始化空的知识列表。知识通过 AddKnowledge 动态添加。
func NewSemanticMemoryAgent(chatModel model.ChatModel) *SemanticMemoryAgent {
	return &SemanticMemoryAgent{
		chatModel:     chatModel,
		knowledgeBase: []string{},
	}
}

// AddKnowledge 向知识列表追加条目。当前实现无去重和上限检查，
func (a *SemanticMemoryAgent) AddKnowledge(ctx context.Context, knowledge string) {
	a.knowledgeBase = append(a.knowledgeBase, knowledge)
	fmt.Printf("已添加知识: %s\n", knowledge)
}

// QueryWithMemory 将用户问题与所有已知知识一同发给模型回答问题。
// 将所有知识作为上下文的做法在知识量小时可行；知识量大时应改用向量检索。
func (a *SemanticMemoryAgent) QueryWithMemory(ctx context.Context, query string) (string, error) {
	// 当前使用全量知识作为上下文（简化方案），只适合知识条目 < 20 的场景。
	// 生产环境应使用向量数据库做 TOPK 检索，避免长上下文带来的 token 成本和注意力稀释。
	context := "相关知识:\n"
	for _, k := range a.knowledgeBase {
		context += fmt.Sprintf("- %s\n", k)
	}

	messages := []*schema.Message{
		schema.SystemMessage("你是一个知识助手，请基于提供的知识回答问题。"),
		schema.UserMessage(fmt.Sprintf("%s\n\n问题: %s", context, query)),
	}

	response, err := a.chatModel.Generate(ctx, messages)
	if err != nil {
		return "", err
	}

	return response.Content, nil
}

// WorkingMemoryAgent 通过一个 map 跟踪多步骤任务的中间结果。
type WorkingMemoryAgent struct {
	chatModel     model.ChatModel
	workingMemory map[string]interface{}
	messages      []*schema.Message
}

// NewWorkingMemoryAgent 初始化工作记忆 map 和系统提示。
// workingMemory 使用 map[string]interface{} 而非具体类型，
func NewWorkingMemoryAgent(chatModel model.ChatModel) *WorkingMemoryAgent {
	return &WorkingMemoryAgent{
		chatModel:     chatModel,
		workingMemory: make(map[string]interface{}),
		messages: []*schema.Message{
			schema.SystemMessage("你是一个助手，能够记住任务执行过程中的中间结果。"),
		},
	}
}

// Chat 将用户输入追加到对话历史、调用模型、并将回复追加回历史。
// 这种"先追加输入→生成→再追加回复"的模式，确保历史始终包含完整的对话轮次。
func (a *WorkingMemoryAgent) Chat(ctx context.Context, userInput string) (string, error) {
	// 将工作记忆的键值对格式化为提示文本拼入用户消息，
	// 让模型显式"看到"当前有哪些中间结果可用。
	memoryContext := "\n当前工作记忆:\n"
	for key, value := range a.workingMemory {
		memoryContext += fmt.Sprintf("- %s: %v\n", key, value)
	}

	a.messages = append(a.messages, schema.UserMessage(userInput+memoryContext))

	response, err := a.chatModel.Generate(ctx, a.messages)
	if err != nil {
		return "", err
	}

	a.messages = append(a.messages, response)

	// 将模型回答记录为当前步骤的中间结果。step_N 作为 key 可保证唯一性和有序性。
	a.workingMemory[fmt.Sprintf("step_%d", len(a.workingMemory)+1)] = response.Content

	fmt.Printf("Agent: %s\n", response.Content)
	return response.Content, nil
}

// MemoryEntry 定义了单条记忆的标准结构，支持时间戳、内容、类型和元数据。
// Type 字段用于区分记忆来源（对话/事实/任务），便于不同类型的检索策略。
type MemoryEntry struct {
	Timestamp time.Time
	Content   string
	Type      string // "conversation", "fact", "task"
	Metadata  map[string]interface{}
}
