# einox 重构设计文档

## 目标

1. 重新划分 `einox/` 包结构，让每个包的职责单一、命名清晰
2. 重写注释，统一为「中文 + 解释为什么这么设计」
3. 增强其他 lab 目录的注释（结构不动，只加注释）

---

## 一、包结构

```
einox/
├── main.go                  # 入口，不变
├── config/
│   └── config.go            # 不变
├── llm/                     # [改] 从 model/ 改名
│   ├── ark.go               # ARKChatModel（自实现 HTTP 调用火山引擎）
│   ├── chat.go              # ChatModel 门面（供 server/workflow 使用）
│   └── embed.go             # Embedder（包装 eino-ext ark，供 RAG 使用）
├── prompt/
│   └── prompt.go            # 不变
├── rag/
│   ├── document.go          # Document、Loader、Splitter
│   ├── store.go             # VectorStore 接口 + MemoryVectorStore
│   ├── embed.go             # Embedder 接口 + MockEmbedder
│   └── retriever.go         # Retriever、RAGPipeline、SimpleRAG
├── server/
│   ├── server.go            # Server 结构体、New、Run、通用 helper
│   ├── chat.go              # 对话/流式/代码/翻译 handler
│   ├── rag.go               # 知识库增删查 handler
│   └── tools.go             # 工具调用 handler
├── tools/
│   └── tools.go             # 不变
├── workflow/
│   ├── chain.go             # 不变
│   └── graph.go             # 不变
└── callback/
    └── callback.go          # 不变
```

### 关键变动说明

| 变动 | 原因 |
|---|---|
| `model/` → `llm/` | 「model」在 Go 语境下太泛（数据模型？AI 模型？），`llm` 明确表示「大语言模型」 |
| `llm/embed.go` 从 `chat.go` 拆出 | Embedder（向量化）和 ChatModel（对话）是两个独立概念，放在一个文件里误导学习者 |
| `rag/embed.go` 从 `vectorstore.go` 拆出 | 接口定义 + Mock 实现单独成文件，更容易找到；`rag` 定义 Embedder 接口，`llm` 提供真实实现 |
| `server/` 拆为 4 个文件 | 404 行的单文件难以阅读，按业务领域拆分后每个文件聚焦一个职责 |

---

## 二、依赖关系

```
main.go → server
server  → config, llm, rag, tools
rag     → (仅标准库 + eino)
llm     → config (仅标准库 + eino)
workflow → llm, prompt, tool (eino)
tools   → (仅标准库 + eino)
prompt  → (仅标准库 + eino)
callback → (仅标准库 + eino)
```

**关键依赖方向：**
- `rag/embed.go` 定义 `Embedder` 接口 → `llm/embed.go` 提供实现（`llm` 不导入 `rag`，靠 Go 隐式接口实现）
- `workflow` 通过 `llm.ChatModel.Inner()` 拿到 Eino 原生 `model.ChatModel` 接口（门面模式）

---

## 三、注释规范

### 3.1 总体原则

- 统一使用**中文**
- 每个注释至少回答一个「为什么」，不止是「是什么」
- 文件级 doc comment 说明「这个文件/包的职责」
- 公开类型/函数必须有注释

### 3.2 注释模板

```go
// Package xxx 提供 xxx 能力。
// 设计上选择 xxx 的原因：……
package xxx

// Xxx 负责 xxx。
// 不同于标准库的 xxx，这里选择手写实现是因为……
type Xxx struct {}

// DoSomething 执行 xxx。
// 为什么先 A 再 B：因为 B 依赖 A 的结果，且 A 有副作用。
func (x *Xxx) DoSomething() {}
```

---

## 四、不动文件清单

以下文件只改注释，不改结构：
- `einox/tools/tools.go`
- `einox/prompt/prompt.go`
- `einox/callback/callback.go`
- `einox/workflow/chain.go`
- `einox/workflow/graph.go`
- `einox/config/config.go`
- 所有 `lab*/` 目录下的文件

---

## 五、实施顺序

1. 创建新目录结构，移动/拆分文件
2. 更新 import 路径
3. 修复 `main.go` 和跨包引用
4. 验证编译通过 (`go build ./einox`)
5. 重写 einox/ 全部注释
6. 重写 lab*/ 全部注释
7. 最终验证编译
