# Day 17: Deep Agent 模式

## 学习目标
掌握 Deep Agent 任务分解与委托模式。

## 代码说明
- 使用 `deep.New` 创建 Deep Agent
- 配置子 Agent 和工具
- Deep Agent 自动分解任务：搜索→整理→撰写→审核
- Deep Agent vs Supervisor 对比

## 验证方法
```bash
go run main.go
```

### 验证标准
- Deep Agent 创建成功
- 搜索工具被调用
- 最终报告包含 "Eino" 和 "调研报告"

## 参考资源
- [Deep Agent 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent/deep)
