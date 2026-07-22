# Day 19: Callback 与 Trace 可观测性

## 学习目标

掌握 Eino 的可观测性机制，为生产环境做准备。

## 核心知识点

- Callback 机制：`callbacks.HandlerBuilder` 构建自定义 Handler
- 五个回调时机：OnStart / OnEnd / OnError / OnStartWithStreamInput / OnEndWithStreamOutput
- `RunInfo` 中的组件类型和节点名称
- 使用 `compose.WithCallbacks` 注入回调
- 关键监控指标：延迟、Token 消耗、工具调用链

## 练习说明

1. 运行 `go run ./day19/skeleton/`，根据 TODO 提示补全代码
2. 使用 `callbacks.NewHandlerBuilder()` 创建自定义 CallbackHandler
3. 记录每个组件的 OnStart/OnEnd 事件，计算耗时
4. 将 Callback 注入到 Chain 或 Agent 执行中
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- 自定义 CallbackHandler 创建成功
- OnStart/OnEnd 事件被正确记录
- 节点名称和耗时正确显示
- Token 使用统计正确

## 参考资源

- [可观测性文档](https://www.cloudwego.io/zh/docs/eino/overview/callback/)
- [Callback 示例](https://github.com/cloudwego/eino-examples/tree/main/devops)
