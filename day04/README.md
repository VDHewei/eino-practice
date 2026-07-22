# Day 04: PromptTemplate 与 ChatTemplate 实战

## 学习目标

掌握提示词模板化，支持变量注入和动态 Prompt 构建。

## 核心知识点

- PromptTemplate 的变量语法 `{variable}` (FString)
- ChatTemplate：将模板组合为消息列表
- 系统提示词 + 用户输入的模板化组合
- Few-shot 示例的模板化注入
- MessagesPlaceholder 动态插入对话历史

## 练习说明

1. 运行 `go run ./day04/skeleton/`，根据 TODO 提示补全代码
2. 完成变量注入模板、历史注入模板、Few-shot 模板
3. 将模板与真实 ChatModel 串联
4. 对照 `solution/` 目录验证

## 验证标准

- 模板变量注入正确
- MessagesPlaceholder 动态插入历史消息
- Few-shot 示例正确注入
- 模板 + ChatModel 串联成功调用
