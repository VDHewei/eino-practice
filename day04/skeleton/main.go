package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 04: PromptTemplate 与 ChatTemplate 实战 ===")
	fmt.Println()

	// 1. 基础 PromptTemplate：变量注入
	fmt.Println("【1】基础 PromptTemplate — 变量注入")
	// TODO: 使用 prompt.FromMessages 创建带变量的模板
	// 提示:
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个{role}，请用{style}的语气回答问题。"),
	//       schema.UserMessage("{question}"),
	//   )
	//   msgs, err := tmpl.Format(ctx, map[string]any{
	//       "role": "Go 语言专家", "style": "简洁专业",
	//       "question": "Go 的 slice 和 array 有什么区别？",
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建基础变量模板并 Format")
	fmt.Println()

	// 2. MessagesPlaceholder — 对话历史注入
	fmt.Println("【2】MessagesPlaceholder — 对话历史注入")
	// TODO: 创建带 MessagesPlaceholder 的模板
	// 提示:
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个编程助手。"),
	//       schema.MessagesPlaceholder("chat_history", true),
	//       schema.UserMessage("{question}"),
	//   )
	fmt.Println("  ⚠️  请完成 TODO: 创建带历史占位符的模板")
	fmt.Println()

	// 3. Few-shot 示例注入
	fmt.Println("【3】Few-shot 示例注入")
	// TODO: 创建带 Few-shot 示例的模板
	// 提示: 在模板中交替添加 UserMessage 和 AssistantMessage 作为示例
	fmt.Println("  ⚠️  请完成 TODO: 创建 Few-shot 模板")
	fmt.Println()

	// 4. 模板与 ChatModel 串联
	fmt.Println("【4】模板与 ChatModel 串联")
	// TODO: 创建 ChatModel，将模板输出传给 ChatModel
	// 提示:
	//   cm, err := llm.NewChatModel(ctx)
	//   msgs, err := tmpl.Format(ctx, vars)
	//   resp, err := cm.Generate(ctx, msgs)
	fmt.Println("  ⚠️  请完成 TODO: 模板 + ChatModel 串联调用")
	fmt.Println()

	// 5. 模板格式说明
	fmt.Println("【5】模板格式说明")
	fmt.Println("  Eino 支持两种模板格式:")
	fmt.Println("  • schema.FString  — Python 风格 {var}")
	fmt.Println("  • schema.Jinja2   — Jinja2 风格 {{var}}")
	fmt.Println()
	fmt.Println("  常用模板组件:")
	fmt.Println("  • schema.SystemMessage(text)          — 系统消息")
	fmt.Println("  • schema.UserMessage(text)            — 用户消息")
	fmt.Println("  • schema.AssistantMessage(text, nil)  — 助手消息")
	fmt.Println("  • schema.MessagesPlaceholder(key, opt)— 动态消息占位符")
	fmt.Println()

	fmt.Println("=== Day 04 完成！===")
	fmt.Println("验证标准: 4种模板用法全部输出正确消息，与 ChatModel 串联成功")

	// 保留导入以避免编译错误，学生填入代码后应删除这些行
	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = schema.FString
}
