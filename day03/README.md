# Day 03: 组件体系全览

## 学习目标
理解 Eino 的组件抽象，知道有哪些核心组件及其接口。

## 代码说明
- 为 6 大组件创建 Mock 实现：ChatModel、Tool、PromptTemplate、Retriever、Embedder、Indexer
- 额外演示 DocumentLoader 和 DocumentTransformer
- 展示 `utils.InferTool` 自动从 Go struct 推断工具 schema
- 展示 schema.Message 在组件间的流转路径

## 验证方法
```bash
go run main.go
```

### 验证标准
- 6 大组件全部显示 ✅
- PromptTemplate 输出 2 条消息（System + User）
- InferTool 成功创建工具

## 参考资源
- [组件设计文档](https://www.cloudwego.io/zh/docs/eino/overview/components/)
