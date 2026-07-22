# Day 12: RAG 进阶 - 向量检索与问答

## 学习目标
完成 RAG 全链路：Embedding → 向量存储 → 检索 → 生成。

## 代码说明
- **MockEmbedder**：基于字符频率的模拟向量化
- **InMemoryVectorStore**：内存向量存储，支持余弦相似度检索
- **VectorRetriever**：实现 `retriever.Retriever` 接口
- 完整 RAG 链路：Question → Retrieve → Augment → Generate

## 验证方法
```bash
go run main.go
```

### 验证标准
- 5 篇文档成功向量化
- 检索结果按相似度排序
- RAG 全链路输出正确回复

## 参考资源
- [Retriever 示例](https://github.com/cloudwego/eino-examples/tree/main/components/retriever)
