# Day 20: Human-in-the-Loop

## 学习目标

掌握 Interrupt/Resume 机制，实现人机协作。

## 核心知识点

- `adk.Interrupt(ctx, info)` 在工具或 Agent 内触发中断
- Runner 的 `Resume` 方法从断点恢复执行
- CheckPointStore 持久化中断状态
- InterruptInfo 包含中断原因和上下文
- 应用场景：审批流程、确认操作、人工标注

## 练习说明

1. 运行 `go run ./day20/skeleton/`，根据 TODO 提示补全代码
2. 创建一个带 Interrupt 的确认工具
3. 构建 Agent，运行并观察中断行为
4. 使用 Runner.Resume 恢复执行
5. 对照 `solution/` 目录验证

## 环境要求

确保 LLM 服务已启动（默认 Ollama localhost:11434），或设置环境变量：
```bash
export LLM_API_KEY="your-key"
export LLM_BASE_API="https://api.openai.com/v1"
export LLM_MODEL="gpt-4o-mini"
```

## 验证标准

- Interrupt 工具创建成功
- Agent 运行时触发中断
- 中断事件包含确认信息
- Resume 恢复执行成功

## 参考资源

- [Human-in-the-Loop 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/human-in-the-loop)
