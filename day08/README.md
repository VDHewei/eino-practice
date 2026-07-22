# Day 08: Graph 编排基础

## 学习目标

掌握 Graph（图编排），实现非线性工作流。

## 核心知识点

- Graph 的 Node / Edge / Branch 概念
- `compose.NewGraph()` 的构建 API
- 添加节点、边、条件分支
- Graph 的编译（Compile）与运行（Invoke/Stream）

## 练习说明

1. 运行 `go run ./day08/skeleton/`，根据 TODO 提示补全代码
2. 构建一个线性图：Start → Classify → Model → End
3. 添加条件分支：根据输入决定走不同路径
4. 用 Graph 实现并行节点
5. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 线性图输出正确回复
- 条件分支正确路由（长文本/短文本）
- 并行节点编译成功
- 用 Graph 重新实现 Chain 输出正确格式
