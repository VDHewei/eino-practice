# Day 05: 自定义 Tool 开发

## 学习目标
学会定义和注册自定义工具，让 LLM 能调用外部功能。

## 代码说明
演示三种创建工具的方式：
1. **结构体实现**：实现 `tool.InvokableTool` 接口（Info + InvokableRun）— WeatherTool
2. **utils.NewTool**：手动定义 schema + 传入函数 — CalculatorTool
3. **utils.InferTool**：从 Go struct 自动推断 schema — TimeTool

### Tool Calling 完整流程
1. `chatModel.BindTools(toolInfos)` 注册工具
2. LLM 返回 ToolCalls（选择工具 + 生成参数）
3. `tool.InvokableRun(ctx, argumentsJSON)` 执行工具
4. 结果包装为 ToolMessage 回传 LLM
5. LLM 基于工具结果生成最终回复

## 验证方法
```bash
go run main.go
```

### 验证标准
- WeatherTool 输出天气信息
- CalculatorTool 四种运算结果正确
- InferTool 自动推断参数 schema

## 参考资源
- [Tool 开发文档](https://www.cloudwego.io/zh/docs/eino/overview/tool/)
- [Todo Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/quickstart/todoagent)
