# Day 02: 第一个 ChatModel 调用

## 学习目标
跑通第一个 LLM 调用，理解 ChatModel 接口。

## 代码说明
- 使用 MockChatModel 实现 `model.ToolCallingChatModel` 接口
- 演示 Generate（同步）和 Stream（流式）两种调用方式
- 展示 System/User/Assistant/Tool 四种消息类型
- 打印 TokenUsage 统计

### 替换为真实 OpenAI
```go
import "github.com/cloudwego/eino-ext/components/model/openai"

model, _ := openai.NewChatModel(ctx, &openai.ChatModelConfig{
    Model:   "gpt-4o-mini",
    APIKey:  os.Getenv("OPENAI_API_KEY"),
    BaseURL: os.Getenv("OPENAI_BASE_URL"),
})
```

## 验证方法
```bash
go run main.go
```

### 验证标准
- Generate 输出包含 "Mock LLM 回复"
- Stream 输出包含 "流式回复" 和多个 chunk
- TokenUsage 统计正确显示

## 参考资源
- [ChatModel 使用说明](https://www.cloudwego.io/zh/docs/eino/core_modules/components/chat_model_guide/)
- [Quickstart Chat 示例](https://github.com/cloudwego/eino-examples/tree/main/quickstart/chat)
