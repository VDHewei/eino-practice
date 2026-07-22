# Day 16: Multi-Agent 编排

## 学习目标
掌握多智能体协作的编排方式。

## 代码说明
- 创建 2 个专业 Agent：研究 Agent、编码 Agent
- 使用 `adk.SetSubAgents` 设置子 Agent
- 主 Agent 协调分配任务
- 展示 Agent 间控制转移（Transfer）
- Agent-as-Tool 模式说明

## 验证方法
```bash
go run main.go
```

### 验证标准
- 2 个子 Agent 创建成功
- 主 Agent 创建成功
- 事件数 > 0
- 工具调用出现

## 参考资源
- [Multi-Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent)
- [Agent Transfer](https://github.com/cloudwego/eino-examples/tree/main/adk/intro/transfer)
