# Day 10: 流式处理全攻略

## 学习目标

深入理解 Eino 的流式处理机制。

## 核心知识点

- Invoke（同步）vs Stream（流式）vs Collect（流式转同步）
- 流式数据的类型：Chunk 类型与合并策略
- 跨组件的流式传递
- 在 Chain / Graph 中使用流式

## 练习说明

1. 运行 `go run ./day10/skeleton/`，根据 TODO 提示补全代码
2. 对同一个 Chain 分别用 Invoke 和 Stream 调用，对比体验
3. 使用 StreamReader 接收流式输出
4. 在 Graph 中使用流式调用
5. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- Invoke 输出完整回复
- Stream 输出流式回复并显示 chunk 数量
- Chain Stream 正确输出
- Collect 收集结果完整
