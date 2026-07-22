# Day 04: PromptTemplate 与 ChatTemplate 实战

## 学习目标
掌握提示词模板化，支持变量注入和动态 Prompt 构建。

## 代码说明
1. 基础变量注入：`{role}`, `{style}`, `{question}`
2. MessagesPlaceholder：动态注入对话历史
3. Few-shot 示例注入：通过模板组合示例
4. 代码审查助手完整模板
5. 模板格式说明（FString vs Jinja2）

## 验证方法
```bash
go run main.go
```

### 验证标准
- 基础模板输出 2 条消息，变量正确替换
- 对话历史模板输出 6 条消息（system + 4 history + 1 user）
- Few-shot 模板输出 5 条消息
- 代码审查模板输出 4 条消息

## 参考资源
- [Prompt 组件示例](https://github.com/cloudwego/eino-examples/tree/main/components/prompt)
