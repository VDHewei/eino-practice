package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 02: 第一个 ChatModel 调用 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel 实例
	// 提示: cm, err := llm.NewChatModel(ctx)
	//       if err != nil { fmt.Printf("❌ 创建失败: %v\n", err); return }
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建失败: %v\n", err)
		return
	}
	_ = cm // 删除此行，用于下面的 Generate 和 Stream 调用
	fmt.Println("  ✅ ChatModel 创建成功（请用 cm 替换此行，调用 Generate 和 Stream）")
	fmt.Println()

	// 2. 构造消息
	fmt.Println("【2】构造消息")
	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "你是一个Go语言助手，用简洁准确的中文回答问题。",
		},
		{
			Role:    schema.User,
			Content: "用一句话介绍Go的goroutine",
		},
	}
	for i, msg := range messages {
		fmt.Printf("  消息[%d]: Role=%s, Content=%s\n", i, msg.Role, msg.Content)
	}
	fmt.Println()

	// 3. 同步调用 Generate
	fmt.Println("【3】同步调用 Generate")
	// TODO: 调用 cm.Generate(ctx, messages) 获取回复
	// 提示: resp, err := cm.Generate(ctx, messages)
	//       if err != nil { fmt.Printf("❌ 调用失败: %v\n", err); return }
	//       fmt.Printf("  回复: %s\n", resp.Content)
	//       if resp.ResponseMeta != nil && resp.ResponseMeta.Usage != nil {
	//           fmt.Printf("  Token 使用: Prompt=%d, Completion=%d, Total=%d\n", ...)
	//       }
	fmt.Println("  ⚠️  请完成 TODO: 调用 cm.Generate(ctx, messages)")
	fmt.Println()

	// 4. 流式调用 Stream
	fmt.Println("【4】流式调用 Stream")
	// TODO: 调用 cm.Stream(ctx, messages) 获取流式回复
	// 提示: streamResult, err := cm.Stream(ctx, messages)
	//       if err != nil { ... }
	//       defer streamResult.Close()
	//       for { chunk, err := streamResult.Recv(); if err == io.EOF { break }; fmt.Print(chunk.Content) }
	fmt.Println("  ⚠️  请完成 TODO: 调用 cm.Stream(ctx, messages)")
	fmt.Println()

	// 5. 消息类型说明
	fmt.Println("【5】消息类型说明")
	msgTypes := []struct {
		role    schema.RoleType
		desc    string
		example string
	}{
		{schema.System, "系统消息", "设定助手角色和行为约束"},
		{schema.User, "用户消息", "用户的输入或问题"},
		{schema.Assistant, "助手消息", "LLM 的回复"},
		{schema.Tool, "工具消息", "工具执行结果回传"},
	}
	for _, mt := range msgTypes {
		fmt.Printf("  • %-10s — %s (%s)\n", mt.role, mt.desc, mt.example)
	}
	fmt.Println()

	// 6. 多轮对话示例
	fmt.Println("【6】多轮对话示例（带历史消息）")
	// TODO: 构造带历史消息的请求，调用 cm.Generate
	fmt.Println("  ⚠️  请完成 TODO: 构造多轮对话消息并调用 Generate")
	fmt.Println()

	fmt.Println("=== Day 02 完成！===")
	fmt.Println("验证标准: ChatModel 创建成功, Generate + Stream 调用返回有效回复")

	_ = io.EOF
	_ = os.Stdout
}
