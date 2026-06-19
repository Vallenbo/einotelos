# einotelos

基于 **CloudWeGo Eino v0.7.8** 的 Go 语言大语言模型应用开发教学项目。

逐模块学习 Eino 框架核心概念，从基础 ChatModel 到完整的 RAG + Agent 应用。

## 项目结构

```
├── einox/                        # Web 应用 — AI 学习助手（对话/RAG/工具调用/SSE）
├── lab01/                        # 聊天快速入门
├── lab02/                        # 工作流与链式调用
├── lab03_ChatModel/              # 生成配置与错误处理
├── lab04_ChatTemplate/           # 提示词工程
├── lab05_Document/               # 文档加载与解析
├── lab06_Embedding/              # 向量化与检索
├── lab07_Lambda/                 # Lambda 函数
├── lab08_Indexer/                # 索引器
├── lab09_Retriever/              # 检索增强生成（RAG）
├── lab10_ToolsNode/              # 工具调用
├── lab11_MultiAgent/             # 多模态（原来命名多 Agent）
├── lab12_ReAct/                  # React Agent 与记忆系统
├── lab13_AdvancedRAG/            # 高级 RAG 技术
├── lab14_StructuredOutput/       # 结构化输出
├── output/                       # 各实验的输出文档
├── go.mod                        # Go 1.25.0
└── note.md                       # 学习笔记
```

| 模块 | 内容 | 状态 |
|------|------|------|
| 一：Eino 全流程指南 | lab01 ~ lab12 | ✅ 完成 |
| 二：Eino 实战项目篇 | einox/ | ✅ 完成 |
| 三：内容增强篇 | lab13 ~ lab14 | ✅ 完成 |

## 前置要求

- Go 1.25+（依赖 `golang.org/x/exp` 等最新特性）
- API Key（可选其一或全部）：
  - **火山引擎 ARK**: `ARK_API_KEY` + `ARK_MODEL_NAME`（einox 及大部分实验）
  - **DeepSeek**: `DEEPSEEK_API_KEY`（lab01）

## 快速开始

### 1. 克隆并安装依赖

```bash
git clone https://github.com/NuyoahCh/einotelos.git && cd einotelos
go mod download
```

### 2. 配置环境变量

```bash
export ARK_API_KEY="your_ark_api_key"
export ARK_MODEL_NAME="ep-2025xxxx-xxxxx"
```

### 3. 运行 Web 应用

```bash
go run ./einox
# 默认端口 8080，访问 http://localhost:8080
# 或指定端口: go run ./einox -port 3000
```

### 4. 运行独立实验

```bash
go run ./lab01/chat_quickstart.go
go run ./lab03_ChatModel/02_callback/option_callback.go
go run ./lab09_Retriever/retrieval_augment.go
```

> 几乎所有实验文件都是 `package main`，可以直接 `go run`。

## 实验路线图

| Lab | 目录 | 主题 | 核心概念 |
|-----|------|------|---------|
| 01 | lab01 | 聊天快速入门 | ChatModel, Generate |
| 02 | lab02 | 工作流与链式调用 | Chain, Graph, Workflow |
| 03 | lab03_ChatModel | 生成配置与错误处理 | 流式生成, Callback, Error Handling |
| 04 | lab04_ChatTemplate | 提示词工程 | Prompt Template, 变量替换, 多路复用 |
| 05 | lab05_Document | 文档加载与解析 | Loader, Parser, Splitter |
| 06 | lab06_Embedding | 向量化与检索 | Embedding, Vector Store |
| 07 | lab07_Lambda | Lambda 函数 | 基础/选项/流式/Collect/Transform Lambda |
| 08 | lab08_Indexer | 索引器 | 独立索引, 编排索引 |
| 09 | lab09_Retriever | 检索增强生成 | RAG 完整实现 |
| 10 | lab10_ToolsNode | 工具调用 | Tool, Function Calling |
| 11 | lab11_MultiAgent | 多模态（原命名） | Vision, Image, Multimodal |
| 12 | lab12_ReAct | Agent 与记忆系统 | React Agent, Multi-Agent, Memory |
| 13 | lab13_AdvancedRAG | 高级 RAG | Multi-Query, HyDE, Hybrid Search, Re-ranking, Self-RAG, Agentic RAG |
| 14 | lab14_StructuredOutput | 结构化输出 | JSON Mode, Function Calling 抽取, Schema 校验, 流式结构化, 发票案例 |

## 环境变量

| 变量 | 用途 | 默认值 |
|------|------|--------|
| `ARK_API_KEY` | 火山引擎 ARK API Key（必需） | — |
| `ARK_MODEL_NAME` | 对话模型 Endpoint ID | `doubao-pro-32k` |
| `ARK_EMBEDDING_MODEL` | 向量模型 | `doubao-embedding` |
| `ARK_BASE_URL` | ARK API 地址 | `https://ark.cn-beijing.volces.com/api/v3` |
| `DEEPSEEK_API_KEY` | DeepSeek API Key（lab01） | — |
| `VECTOR_DB_TYPE` | 向量数据库类型 | `memory` |
| `VECTOR_DB_ADDR` | 向量数据库地址 | `localhost:6379` |

支持 `.env` 文件（已被 `.gitignore` 忽略）。

## 资源

- [Eino 官方文档](https://rcn3ahrrdvjj.feishu.cn/wiki/space/7582137522705140933)
- [Eino 教学视频](https://b23.tv/LLsiHMy)
- [CloudWeGo Eino GitHub](https://github.com/cloudwego/eino)

## 许可证

MIT © 2025 NuyoahCh
