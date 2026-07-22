# Day 12: RAG 进阶 - 向量检索与问答

## 学习目标

完成 RAG 全链路：Embedding → 向量存储 → 检索 → 生成。

## 核心知识点

- Embedding 模型接口与调用
- 向量存储选择（本地 vs 远程）
- Retriever 接口与检索策略
- RAG 全链路：加载 → 切分 → 向量化 → 存储 → 检索 → 生成

## 练习说明

1. 运行 `go run ./day12/skeleton/`，根据 TODO 提示补全代码
2. 实现 MockEmbedder（基于字符频率的模拟向量化）
3. 实现 InMemoryVectorStore（内存向量存储，支持余弦相似度检索）
4. 实现 VectorRetriever（组合 Embedder + VectorStore）
5. 构建 RAG 全链路：Question → Retrieve → Augment → Generate
6. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 文档成功向量化
- 检索结果按相似度排序
- RAG 全链路输出正确回复
