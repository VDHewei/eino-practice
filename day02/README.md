# Day 02: 第一个 ChatModel 调用

## 学习目标

跑通第一个 LLM 调用，理解 ChatModel 接口。

## 核心知识点

- ChatModel 接口定义：Generate / Stream
- 消息类型：System / User / Assistant / Tool Message
- OpenAI 兼容接口的配置（API Key、Base URL、Model）
- 上下文管理：context.Context 的传递

## 练习说明

1. 运行 `go run ./day02/skeleton/`，根据 TODO 提示补全代码
2. 补全后运行，观察真实 LLM 的回复
3. 对照 `solution/` 目录验证你的实现
4. 尝试修改 System 消息，观察回复变化

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- ChatModel 创建成功
- Generate 调用返回有效回复
- Stream 调用输出流式内容
- TokenUsage 统计正确显示
