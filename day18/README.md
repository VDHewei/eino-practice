# Day 18: Supervisor 模式

## 学习目标
掌握 Supervisor 协调者模式。

## 代码说明
- 创建 2 个专家 Agent：研究专家、数学专家
- 使用 `supervisor.New` 创建 Supervisor
- Supervisor 根据问题路由到对应专家
- Sequential / Parallel Agent 模式说明

## 验证方法
```bash
go run main.go
```

### 验证标准
- 2 个专家 Agent 创建成功
- Supervisor 创建成功
- 搜索和计算工具被调用

## 参考资源
- [Supervisor 示例](https://github.com/cloudwego/eino-examples/tree/main/adk/multiagent/supervisor)
