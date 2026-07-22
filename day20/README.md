# Day 20: Human-in-the-Loop

## 学习目标
掌握 Interrupt/Resume 机制，实现人机协作。

## 代码说明
- 创建需要人工确认的邮件发送 Agent
- 模拟 Interrupt（暂停）→ 人工确认 → Resume（恢复）流程
- Checkpoint 持久化说明
- 6 种应用场景
- 完整代码模板

## 验证方法
```bash
go run main.go
```

### 验证标准
- Agent 请求发送邮件
- 人工确认步骤出现
- 邮件发送结果正确
- 恢复执行成功

## 参考资源
- [Human-in-the-Loop 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/human-in-the-loop)
