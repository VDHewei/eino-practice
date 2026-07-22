# Day 05: 自定义 Tool 开发

## 学习目标

学会定义和注册自定义工具，让 LLM 能调用外部功能。

## 核心知识点

- Tool 接口定义：Info() / InvokableRun()
- 工具的 JSON Schema 参数描述（供 LLM 理解）
- 三种工具创建方式：结构体实现、NewTool、InferTool
- Tool Calling 的完整流程：LLM 决策 → 参数提取 → 工具执行 → 结果回传

## 练习说明

1. 运行 `go run ./day05/skeleton/`，根据 TODO 提示补全代码
2. 实现 WeatherTool、CalculatorTool、TimeTool
3. 将工具绑定到 ChatModel，验证 LLM 能正确选择和调用
4. 对照 `solution/` 目录验证

## 验证标准

- 3种工具创建方式全部可用
- 工具绑定到 ChatModel 成功
- LLM 能根据问题选择正确的工具
