# Day 07: Chain 编排入门

## 学习目标

掌握 Chain（链式编排），将多个组件串联为管道。

## 核心知识点

- Chain 的概念：有向无环图（DAG）的线性特例
- `compose.NewChain()` 的 API
- 组件间的数据流转与类型对齐
- 编译时类型检查的优势

## 练习说明

1. 运行 `go run ./day07/skeleton/`，根据 TODO 提示补全代码
2. 用 Chain 串联：PromptTemplate → ChatModel → Lambda
3. 实现一个"摘要链"
4. 观察 Chain + Branch 的条件分支
5. 对照 `solution/` 目录验证

## 验证标准

- Prompt→Model→Lambda 链式调用成功
- 摘要链正确工作
- Chain + Branch 条件分支正确路由
