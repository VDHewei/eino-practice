# Day 14: Agent 基础

## 学习目标

理解 ADK 的设计理念和核心抽象，使用 ChatModel + Tool Calling 实现 ReAct Agent。

## 核心知识点

- Agent 的核心：LLM + Tool Calling 循环
- ReAct 模式：Reasoning + Acting
- 使用 ToolsNode 执行工具调用
- 使用 Graph 编排 Agent 循环
- Agent 事件系统与多轮推理

## 练习说明

1. 运行 `go run ./day14/skeleton/`，根据 TODO 提示补全代码
2. 定义工具（WeatherTool、CalculatorTool）
3. 使用 ChatModel + WithTools 实现 Tool Calling
4. 使用 ToolsNode 在 Graph 中执行工具
5. 用 Graph 编排 ReAct 循环：LLM → ToolCall → ToolResult → LLM
6. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- Agent 创建成功
- 工具调用事件出现
- 最终回复包含工具执行结果
- ReAct 循环正确工作
