# Day 19: Callback 与 Trace 可观测性

## 学习目标
掌握 Eino 的可观测性机制，为生产环境做准备。

## 代码说明
- **LoggingCallbackHandler**：实现 `callbacks.Handler` 接口
- 记录每个组件的 OnStart/OnEnd/OnError 事件
- 计算每个节点的执行耗时
- 展示 `HandlerBuilder` 的使用方式
- OpenTelemetry 集成说明

## 验证方法
```bash
go run main.go
```

### 验证标准
- Callback 日志数量 > 0
- 日志包含 OnStart 和 OnEnd 事件
- 节点名称正确显示

## 参考资源
- [可观测性文档](https://www.cloudwego.io/zh/docs/eino/overview/callback/)
- [Callback 示例](https://github.com/cloudwego/eino-examples/tree/main/devops)
