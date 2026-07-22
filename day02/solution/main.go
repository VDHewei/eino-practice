package main

import (
	"context"
	"fmt"
	"io"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 02: 第一个 ChatModel 调用 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建失败: %v\n", err)
		return
	}
	cfg := llm.DefaultConfig()
	llm.PrintConfig(cfg)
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
	resp, err := cm.Generate(ctx, messages)
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  回复: %s\n", resp.Content)
	if resp.ResponseMeta != nil && resp.ResponseMeta.Usage != nil {
		fmt.Printf("  Token 使用: Prompt=%d, Completion=%d, Total=%d\n",
			resp.ResponseMeta.Usage.PromptTokens,
			resp.ResponseMeta.Usage.CompletionTokens,
			resp.ResponseMeta.Usage.TotalTokens)
	}
	fmt.Println()

	// 4. 流式调用 Stream
	fmt.Println("【4】流式调用 Stream")
	streamResult, err := cm.Stream(ctx, messages)
	if err != nil {
		fmt.Printf("  ❌ 流式调用失败: %v\n", err)
		return
	}
	defer streamResult.Close()

	fmt.Print("  流式输出: ")
	chunkCount := 0
	for {
		chunk, err := streamResult.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\n  ❌ 接收失败: %v\n", err)
			return
		}
		fmt.Print(chunk.Content)
		chunkCount++
	}
	fmt.Printf("\n  (共 %d 个 chunk)\n", chunkCount)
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
	multiMessages := []*schema.Message{
		{Role: schema.System, Content: "你是一个Go语言助手。"},
		{Role: schema.User, Content: "什么是channel？"},
		{Role: schema.Assistant, Content: "Channel是Go语言中用于goroutine间通信的管道，通过make(chan T)创建。"},
		{Role: schema.User, Content: "它和goroutine有什么关系？"},
	}
	resp2, err := cm.Generate(ctx, multiMessages)
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  回复: %s\n", resp2.Content)
	fmt.Println()

	fmt.Println("=== Day 02 完成！===")
	fmt.Println("验证标准: ChatModel 创建成功, Generate + Stream 调用返回有效回复")
	fmt.Println("当前状态: ✅ 第一个 ChatModel 调用完成")
}
