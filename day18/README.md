# Day 18: Supervisor 模式

## 学习目标

掌握 Supervisor 协调者模式。

## 核心知识点

- Supervisor 模式：一个协调者 + 多个专家 Agent
- `supervisor.New` 创建 Supervisor
- Supervisor 的路由决策逻辑
- 专家 Agent 的注册与调用
- Sequential / Parallel Agent 的使用

## 练习说明

1. 运行 `go run ./day18/skeleton/`，根据 TODO 提示补全代码
2. 创建 2 个专家 Agent：研究专家、数学专家
3. 创建 Supervisor Agent 作为协调者
4. 使用 `supervisor.New` 组装 Supervisor 系统
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 2 个专家 Agent 创建成功
- Supervisor Agent 创建成功
- supervisor.New 组装成功
- 问题被路由到正确的专家

## 参考资源

- [Supervisor 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent/supervisor)
