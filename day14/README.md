# Day 14: ADK 初探 - Agent Development Kit

## 学习目标
理解 ADK 的设计理念和核心抽象。

## 代码说明
- 使用 `adk.NewChatModelAgent` 创建 ReAct Agent
- 配置工具（get_weather）和指令
- 使用 `adk.NewRunner` 创建运行器
- 使用 `runner.Query()` 执行对话
- 遍历 `AgentEvent` 事件流

### ADKMockModel 说明
模拟 ReAct 循环：
1. 第一次调用：返回工具调用（get_weather）
2. 第二次调用（工具结果回传后）：返回最终回复

## 验证方法
```bash
go run main.go
```

### 验证标准
- Agent 创建成功
- 工具调用事件出现
- 最终回复包含天气信息
- 事件数 > 0

## 参考资源
- [ADK 文档](https://www.cloudwego.io/zh/docs/eino/overview/adk/)
- [Hello World Agent](https://github.com/cloudwego/eino-examples/tree/main/adk/helloworld)
