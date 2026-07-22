package main

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// MockChatModel 模拟 ChatModel 实现
// 真实使用时替换为 openai.NewChatModel(ctx, &openai.ChatModelConfig{...})
type MockChatModel struct {
	callCount int32
}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)
	_ = count

	// 提取用户消息内容
	var userContent string
	for _, msg := range input {
		if msg.Role == schema.User {
			userContent = msg.Content
		}
	}

	// 模拟 LLM 回复
	response := fmt.Sprintf("[Mock LLM 回复] 你问了: %s\n\nGo 的 goroutine 是轻量级线程，由 Go 运行时管理。", userContent)

	return &schema.Message{
		Role:    schema.Assistant,
		Content: response,
		ResponseMeta: &schema.ResponseMeta{
			Usage: &schema.TokenUsage{
				PromptTokens:     50,
				CompletionTokens: 30,
				TotalTokens:      80,
			},
		},
	}, nil
}

func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	var userContent string
	for _, msg := range input {
		if msg.Role == schema.User {
			userContent = msg.Content
		}
	}

	// 模拟流式输出：将回复分成多个 chunk
	chunks := []string{
		"[Mock LLM 流式回复] ",
		"你问了: ",
		userContent,
		"\n\n",
		"Go 的 goroutine ",
		"是轻量级线程，",
		"由 Go 运行时管理。",
	}

	sr, sw := schema.Pipe[*schema.Message](0)
	go func() {
		defer sw.Close()
		for _, chunk := range chunks {
			sw.Send(&schema.Message{
				Role:    schema.Assistant,
				Content: chunk,
			}, nil)
		}
	}()

	return sr, nil
}

func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error {
	// Mock 实现支持工具绑定
	return nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 02: 第一个 ChatModel 调用 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	cm := &MockChatModel{}
	fmt.Println("  ✅ MockChatModel 创建成功")
	fmt.Println("  (真实使用: openai.NewChatModel(ctx, &openai.ChatModelConfig{...}))")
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

	// 6. ChatModel 接口说明
	fmt.Println("【6】ChatModel 接口说明")
	fmt.Println("  model.ToolCallingChatModel 接口包含:")
	fmt.Println("  • Generate(ctx, messages, opts...) → *schema.Message     // 同步生成")
	fmt.Println("  • Stream(ctx, messages, opts...)  → *StreamReader[Message] // 流式生成")
	fmt.Println("  • BindTools(tools)                → error                   // 绑定工具")
	fmt.Println()

	fmt.Println("=== Day 02 完成！===")
	fmt.Println("验证标准: Generate 返回回复, Stream 输出多个 chunk")
	fmt.Println("当前状态: ✅ ChatModel 调用成功")
}
