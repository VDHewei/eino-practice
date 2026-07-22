# Day 21: 综合实战 - 完整 AI Agent 应用

## 学习目标

综合运用所有知识，构建一个生产级 AI Agent 应用。

## 核心知识点

- ADK 层：ChatModelAgent + Runner + 工具调用
- 编排层：Chain（Template → Model）展示编排能力
- 可观测性：Callback Handler 记录事件
- 多步推理：搜索 → 计算 → 综合报告
- 工具集：search + calculator
- 错误处理与容错

## 练习说明

1. 运行 `go run ./day21/skeleton/`，根据 TODO 提示补全代码
2. 构建一个"智能研究助手" Agent，具备搜索和计算能力
3. 添加自定义 Callback 记录执行过程
4. 使用 Chain 构建辅助摘要链
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- Agent 创建成功并绑定工具
- 搜索和计算工具被正确调用
- Callback 记录执行事件
- Chain 编译成功
- 最终回复包含搜索结果和计算结果

## 参考资源

- [Eino Assistant](https://github.com/cloudwego/eino-examples/tree/main/quickstart/eino_assistant)
- [ChatWithEino](https://github.com/cloudwego/eino-examples/tree/main/quickstart/chatwitheino)
