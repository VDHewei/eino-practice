# Day 13: 检索增强生成完整流程

## 学习目标

综合运用 RAG + Graph 构建一个完整的知识库问答系统。

## 核心知识点

- 端到端 RAG 系统设计
- 文档加载 → 切分 → 向量化 → 存储 → 检索 → 生成
- 用 Graph 编排 RAG 管线
- 答案质量评估

## 练习说明

1. 运行 `go run ./day13/skeleton/`，根据 TODO 提示补全代码
2. 构建 Eino 知识库（多篇文档）
3. 实现 Loader → Splitter → Embedder → Store → Retriever 管线
4. 用 Graph 编排 RAG 管线：retrieve → augment → generate
5. 测试多个不同类型的问题
6. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 知识库构建成功
- RAG Graph 编译成功
- 测试问题全部有回答
- 回答包含关键信息
