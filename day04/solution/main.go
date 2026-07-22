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

	// 4. 模板与 ChatModel 串联
	fmt.Println("【4】模板与 ChatModel 串联")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// 用 Few-shot 模板 + 真实 LLM
	resp, err := cm.Generate(ctx, msgs3)
	if err != nil {
		fmt.Printf("  ❌ LLM 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  🤖 Few-shot 模板 + LLM 回复:\n  %s\n", resp.Content)
	fmt.Println()

	// 用变量注入模板 + 真实 LLM
	resp2, err := cm.Generate(ctx, msgs1)
	if err != nil {
		fmt.Printf("  ❌ LLM 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  🤖 变量模板 + LLM 回复:\n  %s\n", resp2.Content)
	fmt.Println()

	// 5. 代码审查助手完整示例
	fmt.Println("【5】代码审查助手完整示例")
	codeReviewTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是资深 Go 工程师，请审查以下代码并给出建议。\n\n审查维度：\n1. 代码规范\n2. 性能问题\n3. 安全隐患\n4. 可维护性\n\n语言: {language}"),
		schema.MessagesPlaceholder("examples", true),
		schema.UserMessage("请审查以下代码：\n{code}"),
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
	resp3, err := cm.Generate(ctx, msgs4)
	if err != nil {
		fmt.Printf("  ❌ LLM 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  🤖 代码审查结果:\n  %s\n", resp3.Content)
	fmt.Println()

	fmt.Println("=== Day 04 完成！===")
	fmt.Println("验证标准: 4种模板用法全部输出正确消息，与 ChatModel 串联成功")
	fmt.Println("当前状态: ✅ PromptTemplate 实战完成")
}
