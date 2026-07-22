# Eino Go AI Agent 框架 — 21天实战练习

> 基于 CloudWeGo Eino 框架的渐进式学习项目
> 每天一个独立模块，从环境搭建到生产级 AI Agent 开发

## 项目简介

本项目是 [Eino](https://github.com/cloudwego/eino) 框架的 21 天实战练习课程配套代码。每天对应一个独立目录（`day01/` ~ `day21/`），包含完整可运行的 Go 代码。

所有模块均使用 **Mock 实现**，无需 LLM API Key 即可编译运行。代码中标注了如何替换为真实 OpenAI 模型。

## 环境要求

- Go 1.18+
- 依赖：`github.com/cloudwego/eino v0.7.0`

## 快速开始

```bash
# 编译所有模块
go build ./...

# 运行指定模块
go run ./day01/

# 验证指定模块
cd day01 && bash verify.sh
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

## 模块详情

### 第一阶段：基础组件（Day 1-5）

| Day | 主题 | 验证标准 |
|-----|------|----------|
| [Day 01](day01/) | 环境搭建与全景概览 | Go 版本检查 + Eino 依赖导入成功 |
| [Day 02](day02/) | 第一个 ChatModel 调用 | Mock 模型 Generate + Stream 输出正确 |
| [Day 03](day03/) | 组件体系全览 | 6大组件接口 mock 实现验证 |
| [Day 04](day04/) | PromptTemplate 实战 | 模板变量注入 + Few-shot 输出正确 |
| [Day 05](day05/) | 自定义 Tool 开发 | 3种工具创建方式全部可用 |

### 第二阶段：编排（Day 6-10）

| Day | 主题 | 验证标准 |
|-----|------|----------|
| [Day 06](day06/) | 带工具的对话助手 | 多工具选择 + 多轮对话 |
| [Day 07](day07/) | Chain 编排入门 | Prompt→Model→Lambda 链式调用 |
| [Day 08](day08/) | Graph 编排基础 | 条件分支图正确路由 |
| [Day 09](day09/) | Graph 循环与状态 | 写作→评审→修改循环 |
| [Day 10](day10/) | 流式处理全攻略 | Invoke vs Stream 对比 |

### 第三阶段：RAG（Day 11-13）

| Day | 主题 | 验证标准 |
|-----|------|----------|
| [Day 11](day11/) | 文档加载与切分 | 文档加载 + 按字数切分 |
| [Day 12](day12/) | 向量检索与问答 | Mock 检索 + RAG 链 |
| [Day 13](day13/) | 知识库问答系统 | 完整 RAG 管线 |

### 第四阶段：ADK（Day 14-18）

| Day | 主题 | 验证标准 |
|-----|------|----------|
| [Day 14](day14/) | ADK 初探 | ChatModelAgent + Runner 事件迭代 |
| [Day 15](day15/) | ReAct Agent 深入 | 工具调用 + 最终回复 |
| [Day 16](day16/) | Multi-Agent 编排 | Agent 间控制转移 |
| [Day 17](day17/) | Deep Agent 模式 | 任务分解 + 子Agent委托 |
| [Day 18](day18/) | Supervisor 模式 | 协调者 + 专家Agent |

### 第五阶段：进阶（Day 19-21）

| Day | 主题 | 验证标准 |
|-----|------|----------|
| [Day 19](day19/) | Callback 与 Trace | 自定义回调记录调用链 |
| [Day 20](day20/) | Human-in-the-Loop | 中断→恢复流程 |
| [Day 21](day21/) | 综合实战 | 完整 AI Agent 应用 |

## 使用真实 LLM

本项目默认使用 Mock 实现。要使用真实 LLM：

1. 安装 eino-ext：`go get github.com/cloudwego/eino-ext/components/model/openai`
2. 设置环境变量：
   ```bash
   export OPENAI_API_KEY="your-key"
   export OPENAI_MODEL="gpt-4o-mini"
   export OPENAI_BASE_URL="https://api.openai.com/v1" # 可选
   ```
3. 在代码中替换 MockChatModel 为：
   ```go
   import "github.com/cloudwego/eino-ext/components/model/openai"
   
   model, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{
       Model:   os.Getenv("OPENAI_MODEL"),
       APIKey:  os.Getenv("OPENAI_API_KEY"),
       BaseURL: os.Getenv("OPENAI_BASE_URL"),
   })
   ```

## 参考资源

- [Eino 官方文档](https://www.cloudwego.io/zh/docs/eino/)
- [Eino GitHub](https://github.com/cloudwego/eino)
- [Eino Examples](https://github.com/cloudwego/eino-examples)
- [Eino 扩展库](https://github.com/cloudwego/eino-ext)
