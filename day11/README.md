# Day 11: RAG 基础 - 文档加载与切分

## 学习目标
掌握 RAG 的文档处理管线。

## 代码说明
- **MockFileLoader**：实现 `document.Loader` 接口，模拟文件加载
- **SimpleTextSplitter**：实现 `document.Transformer` 接口，按字数切分（带重叠）
- 使用 `parser.TextParser` 解析纯文本
- 展示切分策略对比和文档处理管线

## 验证方法
```bash
go run main.go
```

### 验证标准
- 文档加载成功，显示内容长度
- TextParser 解析成功
- 切分输出多个 chunk，每个 chunk 有正确的元数据

## 参考资源
- [RAG 文档](https://www.cloudwego.io/zh/docs/eino/overview/rag/)
- [Document 示例](https://github.com/cloudwego/eino-examples/tree/main/components/document)
