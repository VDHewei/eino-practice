# Day 11: RAG 基础 - 文档加载与切分

## 学习目标

掌握 RAG 的文档处理管线。

## 核心知识点

- Document Loader：从不同源加载文档
- Text Splitter：文档切分策略（按字数、段落、语义）
- Document Transformer：文档清洗、过滤、增强
- Eino 的 document.Loader 和 document.Transformer 接口

## 练习说明

1. 运行 `go run ./day11/skeleton/`，根据 TODO 提示补全代码
2. 实现自定义 FileLoader（实现 document.Loader 接口）
3. 实现 SimpleTextSplitter（实现 document.Transformer 接口）
4. 使用 parser.TextParser 解析纯文本
5. 对照 `solution/` 目录验证你的实现

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 文档加载成功，显示内容长度
- TextParser 解析成功
- 切分输出多个 chunk，每个 chunk 有正确的元数据
