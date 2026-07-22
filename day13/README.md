# Day 13: 周末练习日 - 构建知识库问答系统

## 学习目标
综合运用 RAG + Graph 构建一个完整的知识库问答系统。

## 代码说明
- 构建 Eino 知识库（7 篇文档）
- 用 Graph 编排 RAG 管线：retrieve → augment → generate
- 测试 5 个不同类型的问题
- 答案质量评估维度

## 验证方法
```bash
go run main.go
```

### 验证标准
- 知识库构建成功（7 篇文档）
- RAG Graph 编译成功
- 5 个测试问题全部有回答
- 回答包含 "CloudWeGo"

## 参考资源
- [Eino Assistant 示例](https://github.com/cloudwego/eino-examples/tree/main/quickstart/eino_assistant)
