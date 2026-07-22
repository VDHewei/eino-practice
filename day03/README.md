# Day 03: 组件体系全览

## 学习目标

理解 Eino 的组件抽象，知道有哪些核心组件及其接口。

## 核心知识点

- 六大核心组件：ChatModel、Tool、PromptTemplate、Retriever、Document Loader、Lambda
- 组件接口设计：统一的 Input/Output/Option/Stream 范式
- 组件的可组合性：每个组件都可以独立使用，也可以参与编排
- 内置实现 vs 自定义实现

## 练习说明

1. 运行 `go run ./day03/skeleton/`，根据 TODO 提示补全代码
2. 理解每个组件的核心接口方法
3. 尝试自己写一个自定义 Tool（如 GrepTool）
4. 对照 `solution/` 目录验证

## 验证标准

- 六大组件的接口签名理解正确
- Mock 实现验证通过
- PromptTemplate 与真实 ChatModel 串联成功
