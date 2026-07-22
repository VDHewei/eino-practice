# Day 15: ReAct Agent 深入

## 学习目标
深入 ReAct 模式，掌握 Agent 的高级配置。

## 代码说明
- **MultiStepMockModel**：模拟多步 ReAct 推理
  - 第一步：调用 search 工具搜索
  - 第二步：调用 calculator 工具计算
  - 第三步：综合结果给出最终回复
- 展示 MaxIterations 限制
- 展示不同 Instruction 对 Agent 行为的影响
- 错误恢复机制说明

## 验证方法
```bash
go run main.go
```

### 验证标准
- 搜索工具被调用
- 计算工具被调用
- 最终回复包含 "goroutine" 和 "32"
- 步骤数 > 0

## 参考资源
- [ReAct Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/flow/agent/react)
