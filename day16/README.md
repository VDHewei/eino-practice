# Day 16: Multi-Agent 编排

## 学习目标

掌握多智能体协作的编排方式。

## 核心知识点

- Agent 间的控制转移（Transfer）
- `adk.SetSubAgents` 设置子 Agent
- `adk.NewAgentTool` 将 Agent 封装为工具
- 上下文在多 Agent 间的自动管理
- 主 Agent 协调分配任务

## 练习说明

1. 运行 `go run ./day16/skeleton/`，根据 TODO 提示补全代码
2. 创建 2 个专业 Agent：研究 Agent、编码 Agent
3. 使用 SetSubAgents 实现主 Agent → 子 Agent 的控制转移
4. 使用 NewAgentTool 实现 Agent-as-Tool 模式
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 2 个子 Agent 创建成功
- 主 Agent 创建成功
- SetSubAgents 绑定成功
- Agent 间控制转移正常工作
- Agent-as-Tool 模式调用成功

## 参考资源

- [Multi-Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent)
- [Agent Transfer](https://github.com/cloudwego/eino-examples/tree/main/adk/intro/transfer)
