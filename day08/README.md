# Day 08: Graph 编排基础

## 学习目标
掌握 Graph（图编排），实现非线性工作流。

## 代码说明
1. 基础线性图：Template → Model → End
2. 条件分支图：classify → handle_long / handle_short
3. 并行节点图：keywords + wordcount 并行执行
4. 用 Graph 重新实现 Chain 功能
5. Graph vs Chain 对比

## 验证方法
```bash
go run main.go
```

### 验证标准
- 线性图输出 "Graph Model"
- 条件分支正确路由（长文本/短文本）
- 并行图编译成功
- Graph 重新实现 Chain 输出正确格式

## 参考资源
- [Graph 示例](https://github.com/cloudwego/eino-examples/tree/main/compose/graph)
