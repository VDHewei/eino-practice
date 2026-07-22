# Day 09: Graph 进阶 - 循环与状态管理

## 学习目标
掌握 Graph 的循环边和共享状态，实现复杂工作流。

## 代码说明
1. 写作→评审→修改循环：模拟 AI 写作助手的多轮优化
2. Graph 循环边概念说明
3. 带状态的图：分类→处理→升级流程
4. 共享状态管理和防死循环策略

## 验证方法
```bash
go run main.go
```

### 验证标准
- 写作循环最终分数 ≥ 8
- 循环不超过最大轮数
- 技术问题路由到"升级处理"
- 一般问题路由到"通用处理"

## 参考资源
- [Two Model Chat 示例](https://github.com/cloudwego/eino-examples/tree/main/compose/graph)
