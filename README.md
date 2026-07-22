# Eino Go AI Agent 框架 — 21天实战练习

> 基于 CloudWeGo Eino 框架的渐进式学习项目
> 每天一个独立模块，从环境搭建到生产级 AI Agent 开发
> **真实 LLM 调用 + 骨架填空练习模式**

## 项目简介

本项目是 [Eino](https://github.com/cloudwego/eino) 框架的 21 天实战练习课程配套代码。每天对应一个独立目录（`day01/` ~ `day21/`），包含**骨架代码**和**完整答案**。

### 练习模式

- **skeleton/** — 骨架代码，关键部分用 `// TODO:` 标记，需要你补全
- **solution/** — 完整可运行的参考答案

### 真实 LLM 调用

所有模块使用**真实 LLM 调用**（通过 OpenAI 兼容接口），支持：
- 🏠 **Ollama**（本地，默认，无需 API Key）
- ☁️ **OpenAI** / **DeepSeek** / 其他兼容 API

## 环境要求

- **Go 1.22+**（eino-ext 依赖需要）
- 依赖：`github.com/cloudwego/eino v0.7.13` + `eino-ext/components/model/openai v0.1.13`

## 快速开始

### 1. 配置 LLM

**方式 A：本地 Ollama（推荐，零成本）**

```bash
# 安装 Ollama: https://ollama.com
ollama pull qwen2.5

# 默认配置已指向 Ollama，无需设置环境变量
```

**方式 B：OpenAI / DeepSeek 等云端 API**

```bash
export LLM_API_KEY="your-api-key"
export LLM_BASE_API="https://api.openai.com/v1"  # 或 DeepSeek: https://api.deepseek.com/v1
export LLM_MODEL="gpt-4o-mini"                    # 或 deepseek-chat
```

### 2. 运行练习

```bash
# 运行骨架代码（需要补全 TODO）
go run ./day02/skeleton/

# 运行完整答案
go run ./day02/solution/

# 编译所有模块
go build ./...
```

### 3. 环境变量说明

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `LLM_API_KEY` | API 密钥 | `ollama`（Ollama 不需要真实 key） |
| `LLM_BASE_API` | API 地址 | `http://localhost:11434/v1` |
| `LLM_MODEL` | 模型名称 | `qwen2.5` |

## 项目结构

```
eino-practice/
├── README.md                    # 本文件
├── go.mod                       # Go 模块定义
├── pkg/
│   └── llm/
│       └── config.go            # 统一 LLM 配置（读取环境变量，创建 ChatModel）
├── day01/
│   ├── README.md                # 学习目标 + 练习说明
│   ├── skeleton/
│   │   └── main.go              # 骨架代码（TODO 标记）
│   └── solution/
│       └── main.go              # 完整参考答案
├── day02/ ... day07/            # Day 01-07 已完成
└── day08/ ... day21/            # 待重构（即将更新）
```

## 学习路线

| 阶段 | 天数 | 主题 | 核心技能 |
|------|------|------|----------|
| 基础组件 | Day 1-5 | 环境搭建、ChatModel、组件体系、PromptTemplate、自定义Tool | Eino 基础 API |
| 综合练习 | Day 6 | 带工具的对话助手 | 工具+模型串联 |
| 编排 | Day 7-10 | Chain、Graph、循环与状态、流式处理 | compose 编排框架 |
| RAG | Day 11-13 | 文档加载、向量检索、知识库问答 | RAG 全链路 |
| ADK | Day 14-18 | ReAct Agent、Multi-Agent、Deep Agent、Supervisor | Agent 开发 |
| 进阶 | Day 19-21 | 可观测性、人机协作、综合实战 | 生产级能力 |

## 模块详情（Day 01-07 已完成）

| Day | 主题 | skeleton TODO | 验证标准 |
|-----|------|---------------|----------|
| [Day 01](day01/) | 环境搭建与全景概览 | Go 版本检查、LLM 配置验证 | Go 1.22+, 配置就绪 |
| [Day 02](day02/) | 第一个 ChatModel 调用 | 创建 ChatModel、调用 Generate/Stream | 真实 LLM 回复 |
| [Day 03](day03/) | 组件体系全览 | ChatModel + PromptTemplate 调用 | 6大组件理解 |
| [Day 04](day04/) | PromptTemplate 实战 | 变量模板、历史注入、Few-shot | 模板 + LLM 串联 |
| [Day 05](day05/) | 自定义 Tool 开发 | WeatherTool、InferTool、WithTools | Tool Calling 流程 |
| [Day 06](day06/) | 带工具的对话助手 | 多工具注册、多轮对话 | 3工具正确调用 |
| [Day 07](day07/) | Chain 编排入门 | Chain 构建、Compile、Invoke | 4种 Chain 用法 |

## 统一配置

项目提供 `pkg/llm` 包，统一管理 LLM 连接配置：

```go
import "eino-practice/pkg/llm"

// 使用默认配置（Ollama 本地）
cm, err := llm.NewChatModel(ctx)

// 自定义配置
cm, err := llm.NewChatModelWithConfig(ctx, &llm.Config{
    APIKey:  "your-key",
    BaseURL: "https://api.openai.com/v1",
    Model:   "gpt-4o-mini",
})

// 打印当前配置
cfg := llm.DefaultConfig()
llm.PrintConfig(cfg)
```

## 练习指南

1. **先看 README**：每个 day 目录下有 README.md，说明学习目标和练习要求
2. **从 skeleton 开始**：运行骨架代码，根据 TODO 提示补全
3. **对照 solution**：完成后对照参考答案验证
4. **修改实验**：尝试修改参数、提示词，观察 LLM 行为变化
5. **不需要 API Key**：本地安装 Ollama 即可开始练习

## 参考资源

- [Eino 官方文档](https://www.cloudwego.io/zh/docs/eino/)
- [Eino GitHub](https://github.com/cloudwego/eino)
- [Eino Examples](https://github.com/cloudwego/eino-examples)
- [Eino 扩展库](https://github.com/cloudwego/eino-ext)
- [Ollama 官网](https://ollama.com)
