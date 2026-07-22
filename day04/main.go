package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 04: PromptTemplate 与 ChatTemplate 实战 ===")
	fmt.Println()

	// 1. 基础 PromptTemplate：变量注入
	fmt.Println("【1】基础 PromptTemplate — 变量注入")
	tmpl1 := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}，请用{style}的语气回答问题。"),
		schema.UserMessage("{question}"),
	)
	msgs1, err := tmpl1.Format(ctx, map[string]any{
		"role":     "Go 语言专家",
		"style":    "简洁专业",
		"question": "Go 语言的 slice 和 array 有什么区别？",
	})
	if err != nil {
		fmt.Printf("  ❌ 格式化失败: %v\n", err)
		return
	}
	for i, msg := range msgs1 {
		fmt.Printf("  msg[%d] [%s]: %s\n", i, msg.Role, msg.Content)
	}
	fmt.Println()

	// 2. MessagesPlaceholder — 对话历史注入
	fmt.Println("【2】MessagesPlaceholder — 对话历史注入")
	tmpl2 := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个编程助手。"),
		schema.MessagesPlaceholder("chat_history", true),
		schema.UserMessage("{question}"),
	)
	msgs2, err := tmpl2.Format(ctx, map[string]any{
		"chat_history": []*schema.Message{
			schema.UserMessage("什么是 goroutine？"),
			schema.AssistantMessage("goroutine 是 Go 的轻量级线程。", nil),
			schema.UserMessage("如何创建？"),
			schema.AssistantMessage("使用 go 关键字：go func(){}()。", nil),
		},
		"question": "它和线程有什么区别？",
	})
	if err != nil {
		fmt.Printf("  ❌ 格式化失败: %v\n", err)
		return
	}
	fmt.Printf("  总消息数: %d (system + 4 history + 1 user)\n", len(msgs2))
	for i, msg := range msgs2 {
		fmt.Printf("  msg[%d] [%s]: %s\n", i, msg.Role, msg.Content)
	}
	fmt.Println()

	// 3. Few-shot 示例注入
	fmt.Println("【3】Few-shot 示例注入")
	tmpl3 := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个代码审查助手。请根据示例判断代码是否规范。"),
		// Few-shot 示例
		schema.UserMessage("代码: if x==true { return }"),
		schema.AssistantMessage("不规范：应使用 if x { return }，不需要与 true 比较。", nil),
		schema.UserMessage("代码: if err != nil { log.Fatal(err) }"),
		schema.AssistantMessage("规范：正确处理了错误，使用 log.Fatal 记录。", nil),
		// 实际要审查的代码
		schema.UserMessage("代码: {code}"),
	)
	msgs3, err := tmpl3.Format(ctx, map[string]any{
		"code": "defer file.Close()",
	})
	if err != nil {
		fmt.Printf("  ❌ 格式化失败: %v\n", err)
		return
	}
	fmt.Printf("  总消息数: %d (system + 2 few-shot pairs + 1 actual)\n", len(msgs3))
	for i, msg := range msgs3 {
		fmt.Printf("  msg[%d] [%s]: %s\n", i, msg.Role, msg.Content)
	}
	fmt.Println()

	// 4. 代码审查助手模板（完整示例）
	fmt.Println("【4】代码审查助手模板（完整示例）")
	codeReviewTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是资深 Go 工程师，请审查以下代码并给出建议。

审查维度：
1. 代码规范
2. 性能问题
3. 安全隐患
4. 可维护性

语言: {language}`),
		schema.MessagesPlaceholder("examples", true),
		schema.UserMessage(`请审查以下代码：
{{.code}}`),
	)

	codeToReview := `func processData(data []byte) error {
    result := string(data)
    fmt.Println(result)
    return nil
}`

	msgs4, err := codeReviewTemplate.Format(ctx, map[string]any{
		"language": "Go",
		"code":     codeToReview,
		"examples": []*schema.Message{
			schema.UserMessage("func main(){fmt.Println(\"hi\")}"),
			schema.AssistantMessage("建议：1. 添加错误处理 2. 使用 log 代替 fmt.Println", nil),
		},
	})
	if err != nil {
		fmt.Printf("  ❌ 格式化失败: %v\n", err)
		return
	}
	fmt.Printf("  总消息数: %d\n", len(msgs4))
	for i, msg := range msgs4 {
		content := msg.Content
		if len(content) > 80 {
			content = content[:80] + "..."
		}
		fmt.Printf("  msg[%d] [%s]: %s\n", i, msg.Role, content)
	}
	fmt.Println()

	// 5. 模板格式说明
	fmt.Println("【5】模板格式说明")
	fmt.Println("  Eino 支持两种模板格式:")
	fmt.Println("  • schema.FString  — Go text/template 语法 {{.Var}}")
	fmt.Println("  • schema.Jinja2   — Jinja2 语法 {{var}}")
	fmt.Println()
	fmt.Println("  常用模板组件:")
	fmt.Println("  • schema.SystemMessage(text)       — 系统消息")
	fmt.Println("  • schema.UserMessage(text)         — 用户消息")
	fmt.Println("  • schema.AssistantMessage(text,nil)— 助手消息")
	fmt.Println("  • schema.MessagesPlaceholder(key,  — 动态消息占位符")
	fmt.Println("      optional)")
	fmt.Println()

	// 6. 与 ChatModel 串联（概念演示）
	fmt.Println("【6】模板与 ChatModel 串联概念")
	fmt.Println("  PromptTemplate.Format(ctx, vars) → []*schema.Message")
	fmt.Println("  → 传入 ChatModel.Generate(ctx, messages)")
	fmt.Println("  → 获得回复")
	fmt.Println()
	fmt.Println("  在 Day 07 中，我们将用 compose.Chain 将它们自动串联。")
	fmt.Println()

	fmt.Println("=== Day 04 完成！===")
	fmt.Println("验证标准: 4种模板用法全部输出正确消息")
	fmt.Println("当前状态: ✅ PromptTemplate 实战完成")
}
