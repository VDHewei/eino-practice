# Day 17: Deep Agent 模式

## 学习目标

掌握 Deep Agent 任务分解与委托模式。

## 核心知识点

- Deep Agent 的设计理念：任务分解 + 子 Agent 委托 + 进度追踪
- `deep.New` 创建 Deep Agent
- Deep Agent 的内置工具：write_todos（任务规划）、task（子 Agent 委托）
- Deep Agent vs Supervisor 的区别
- 配置 SubAgents 和自定义工具

## 练习说明

1. 运行 `go run ./day17/skeleton/`，根据 TODO 提示补全代码
2. 使用 `deep.New` 创建 Deep Agent
3. 配置子 Agent 和搜索工具
4. 观察 Deep Agent 自动分解任务的行为
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- Deep Agent 创建成功
- 搜索工具被调用
- Deep Agent 自动分解任务
- 最终回复包含搜索结果

## 参考资源

- [Deep Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent/deep)
- [DeepAgents 文档](https://www.cloudwego.io/docs/eino/core_modules/eino_adk/agent_implementation/deepagents/)
