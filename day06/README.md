# Day 06: 周末练习日 - 带工具的对话助手

## 学习目标
综合运用 Day 1-5 知识，构建一个完整的带工具对话助手。

## 代码说明
- **SmartMockChatModel**：根据用户输入内容决定调用哪个工具
- 3 个工具：天气查询、四则运算、时间查询
- 多轮对话：维护 history 实现上下文连续
- 完整 Tool Calling 流程：LLM决策 → 参数提取 → 工具执行 → 结果回传 → 最终回复

## 验证方法
```bash
go run main.go
```

### 验证标准
- 天气查询触发 get_weather 工具
- 计算请求触发 calculator 工具，结果正确
- 时间查询触发 get_time 工具
- 普通问候不触发工具，直接回复

## 参考资源
- [Todo Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/quickstart/todoagent)
- [Tool Call Agent](https://github.com/cloudwego/eino-examples/tree/main/compose/graph/tool_call_once)
