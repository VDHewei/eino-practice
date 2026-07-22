# Day 15: ReAct Agent 深入

## 学习目标

深入 ReAct 模式，掌握 Agent 的高级配置。

## 核心知识点

- ReAct 循环的完整流程：推理 → 行动 → 观察
- `adk.NewChatModelAgent` 创建 ReAct Agent
- `adk.NewRunner` + `runner.Query` 运行 Agent
- MaxIterations 限制与终止条件
- 工具选择策略与 Instruction 设计
- AgentEvent 事件处理

## 练习说明

1. 运行 `go run ./day15/skeleton/`，根据 TODO 提示补全代码
2. 创建带工具的 ChatModelAgent，观察 ReAct 循环
3. 配置不同的 MaxIterations，观察超限行为
4. 设计不同 Instruction，对比 Agent 行为差异
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- ChatModelAgent 创建成功并绑定工具
- ReAct 循环正确执行：工具被调用，最终回复合理
- MaxIterations 限制生效
- AgentEvent 事件被正确处理

## 参考资源

- [ReAct Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/flow/agent/react)
- [ADK 快速入门](https://cloudwego.cn/zh/docs/eino/core_modules/eino_adk/agent_quickstart/)
