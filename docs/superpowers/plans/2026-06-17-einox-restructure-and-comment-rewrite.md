# einox 重构 + 注释重写 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 重新划分 einox/ 包结构 + 重写全部注释（中文 + 解释为什么）

**Architecture:** `model/` → `llm/`，`rag/` 拆分 embed 接口，`server/` 按业务拆文件

**Tech Stack:** Go, CloudWeGo Eino v0.7.8

---

### Task 1: 创建新目录结构

**Files:**
- Create: `einox/llm/` (目录)
- Create: `einox/rag/embed.go`
- Create: `einox/rag/store.go`
- Create: `einox/llm/embed.go`
- Create: `einox/server/chat.go`
- Create: `einox/server/rag.go`
- Create: `einox/server/tools.go`

- [ ] **Step 1: 创建目录**

```bash
mkdir einox\llm
```

### Task 2: 拆分 rag/vectorstore.go → embed.go + store.go

**Files:**
- Create: `einox/rag/embed.go`
- Create: `einox/rag/store.go`
- Delete: `einox/rag/vectorstore.go`

Read `einox/rag/vectorstore.go` — 它包含 Embedder 接口、MockEmbedder、VectorStore 接口、MemoryVectorStore、cosineSimilarity、generateID。

- [ ] **Step 1: 创建 `einox/rag/embed.go`**

内容: Embedder 接口 + MockEmbedder (含 EmbedStrings 实现) + NewMockEmbedder + 所有辅助函数（cosineSimilarity 部分移到 store.go）

- [ ] **Step 2: 创建 `einox/rag/store.go`**

内容: VectorStore 接口 + MemoryVectorStore (含 Add/Search/Delete/Clear/Count) + cosineSimilarity + generateID

- [ ] **Step 3: 删除 `einox/rag/vectorstore.go`**

```bash
rm einox\rag\vectorstore.go
```

### Task 3: 拆分 model/ → llm/ (ark.go + chat.go + embed.go)

**Files:**
- Move: `einox/model/ark.go` → `einox/llm/ark.go`
- Create: `einox/llm/chat.go` (从 model/chat.go 改造)
- Create: `einox/llm/embed.go` (从 model/chat.go 拆出 Embedder)
- Delete: `einox/model/` (移除空目录，如果非空则保留)

- [ ] **Step 1: 复制 `einox/model/ark.go` → `einox/llm/ark.go`**

将 package 声明从 `package model` 改为 `package llm`。

- [ ] **Step 2: 创建 `einox/llm/chat.go`**

从原 `model/chat.go` 复制，但去掉 Embedder 相关代码（移到 embed.go）。package 改为 `llm`。保留 ChatModel 门面（含 Inner()）。

- [ ] **Step 3: 创建 `einox/llm/embed.go`**

新文件，package llm。包含 Embedder 结构体（包装 eino-ext ark.NewEmbedder），以及 EmbedStrings、NewEmbedder 方法。

- [ ] **Step 4: 删除旧文件**

```bash
rm einox\model\ark.go
rm einox\model\chat.go
```

如果 `einox\model\` 为空则删除目录。

### Task 4: 拆分 server/server.go → chat.go + rag.go + tools.go

**Files:**
- Create: `einox/server/chat.go`
- Create: `einox/server/rag.go`
- Create: `einox/server/tools.go`
- Modify: `einox/server/server.go` (只保留 Server struct、New、Run、writeJSON、buildMessages、请求响应类型)

将原 server.go 中的 handle 函数按领域拆到三个新文件中，所有文件保持 `package server`。

- [ ] **Step 1: 创建 `einox/server/chat.go`**

handleChat、handleChatStream、handleCode、handleTranslate、handleChatWithPrompt

- [ ] **Step 2: 创建 `einox/server/rag.go`**

handleKnowledgeQuery、handleKnowledgeAdd、handleKnowledgeClear、KnowledgeRequest

- [ ] **Step 3: 创建 `einox/server/tools.go`**

handleTools、executeTool、ToolRequest

- [ ] **Step 4: 精简 `einox/server/server.go`**

只保留 Server struct、New、Run、writeJSON、buildMessages、ChatRequest、HistoryMessage、ChatResponse、staticFiles embed

### Task 5: 更新所有 import 路径

**Files:**
- Modify: `einox/main.go`
- Modify: `einox/server/server.go`
- Modify: `einox/server/chat.go`
- Modify: `einox/server/rag.go`
- Modify: `einox/server/tools.go`
- Modify: `einox/workflow/chain.go`
- Modify: `einox/workflow/graph.go`

把所有 `einox/model` 的 import 改为 `einox/llm`。

- [ ] **Step 1: 检查并更新所有 `einox/model` → `einox/llm`**

```bash
rg "einox/model" einox/ --files-with-matches
```

逐个更新文件。

- [ ] **Step 2: 验证编译**

```bash
go build ./einox
```

### Task 6: 重写 einox/ 全部注释（按文件批处理）

**Files:**
- Modify: `einox/main.go`
- Modify: `einox/config/config.go`
- Modify: `einox/llm/ark.go`
- Modify: `einox/llm/chat.go`
- Modify: `einox/llm/embed.go`
- Modify: `einox/prompt/prompt.go`
- Modify: `einox/rag/document.go`
- Modify: `einox/rag/embed.go`
- Modify: `einox/rag/store.go`
- Modify: `einox/rag/retriever.go`
- Modify: `einox/server/*.go`
- Modify: `einox/tools/tools.go`
- Modify: `einox/workflow/*.go`
- Modify: `einox/callback/callback.go`

注释规范：
- 中文
- 文件级 doc comment 说明「为什么有这个包/文件」
- 每个公开类型/函数：说明「是什么」+「为什么这么设计」
- 关键算法/流程：解释背后的思路
- 删除无增量信息的注释（如 `// Generate 生成响应` 这种）

- [ ] **Step 1: main.go + config + prompt**
- [ ] **Step 2: llm/ (ark.go, chat.go, embed.go)**
- [ ] **Step 3: rag/ (document.go, embed.go, store.go, retriever.go)**
- [ ] **Step 4: server/ (server.go, chat.go, rag.go, tools.go)**
- [ ] **Step 5: tools + callback + workflow**

### Task 7: 重写 lab*/ 全部注释（结构不动）

**Files:** 所有 `lab*/**/*.go`

遍历所有 lab 目录，为每个 Go 文件重写注释。不改代码结构，只改注释。

- [ ] **Step 1: lab01**
- [ ] **Step 2: lab02**
- [ ] **Step 3: lab03**
- [ ] **Step 4: lab04**
- [ ] **Step 5: lab05**
- [ ] **Step 6: lab06**
- [ ] **Step 7: lab07**
- [ ] **Step 8: lab08**
- [ ] **Step 9: lab09**
- [ ] **Step 10: lab10**
- [ ] **Step 11: lab11**
- [ ] **Step 12: lab12**

### Task 8: 最终验证

- [ ] **Step 1: 编译验证**

```bash
go build ./einox
```

- [ ] **Step 2: 检查所有 lab 文件编译**

```bash
go vet ./lab01/... ./lab02/... ./lab03/... ./lab04/... ./lab05/... ./lab06/... ./lab07/... ./lab08/... ./lab09/... ./lab10/... ./lab11/... ./lab12/...
```
