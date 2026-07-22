# Day 09: Graph 进阶 - 循环与状态管理

## 学习目标

掌握 Graph 的循环边和共享状态，实现复杂工作流。

## 核心知识点

- Graph 中的循环边（Loop Edge）
- 共享状态（Shared State）在节点间传递
- 状态读写与并发安全
- 实际模式：重试循环、迭代优化、多轮决策

## 练习说明

1. 运行 `go run ./day09/skeleton/`，根据 TODO 提示补全代码
2. 实现一个"写作→评审→修改"循环图，直到评分达标
3. 使用 WithGenLocalState 共享状态在节点间传递
4. 设置最大循环次数防止死循环
5. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 写作循环最终分数 ≥ 8
- 循环不超过最大轮数
- 共享状态正确传递
- 条件分支正确路由
