package main

import (
	"context"
	"fmt"
	"io"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 10: 流式处理全攻略 ===")
	fmt.Println()

	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	messages := []*schema.Message{
		{Role: schema.System, Content: "你是一个Go语言助手，用简洁的中文回答。"},
		{Role: schema.User, Content: "用一句话介绍Go的channel"},
	}

	// ========== 1. Invoke vs Stream 对比 ==========
	fmt.Println("【1】Invoke vs Stream 对比")

	// Invoke 同步调用
	resp, err := cm.Generate(ctx, messages)
	if err != nil {
		fmt.Printf("  ❌ Generate 失败: %v\n", err)
		return
	}
	fmt.Printf("  [Invoke] %s\n", resp.Content)

	// Stream 流式调用
	stream, err := cm.Stream(ctx, messages)
	if err != nil {
		fmt.Printf("  ❌ Stream 失败: %v\n", err)
		return
	}
	defer stream.Close()

	fmt.Print("  [Stream] ")
	chunkCount := 0
	for {
		chunk, err := stream.Recv()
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

	// ========== 2. Chain 中的流式处理 ==========
	fmt.Println("【2】Chain 中的流式处理")
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}。"),
		schema.UserMessage("{question}"),
	)

	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
		AppendChatModel(cm, compose.WithNodeName("model"))

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// Chain Invoke
	out, err := r.Invoke(ctx, map[string]any{"role": "Go 专家", "question": "什么是context？"})
	if err != nil {
		fmt.Printf("  ❌ Chain Invoke 失败: %v\n", err)
		return
	}
	fmt.Printf("  [Chain Invoke] %s\n", out.Content)

	// Chain Stream
	chainStream, err := r.Stream(ctx, map[string]any{"role": "Go 专家", "question": "什么是context？"})
	if err != nil {
		fmt.Printf("  ❌ Chain Stream 失败: %v\n", err)
		return
	}
	defer chainStream.Close()

	fmt.Print("  [Chain Stream] ")
	for {
		chunk, err := chainStream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\n  ❌ 接收失败: %v\n", err)
			return
		}
		fmt.Print(chunk.Content)
	}
	fmt.Println()
	fmt.Println()

	// ========== 3. Graph 中的流式处理 ==========
	fmt.Println("【3】Graph 中的流式处理")
	g := compose.NewGraph[map[string]any, *schema.Message]()
	g.AddChatTemplateNode("prompt", tmpl)
	g.AddChatModelNode("model", cm)
	g.AddEdge(compose.START, "prompt")
	g.AddEdge("prompt", "model")
	g.AddEdge("model", compose.END)

	rg, err := g.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	graphStream, err := rg.Stream(ctx, map[string]any{"role": "翻译助手", "question": "Hello World"})
	if err != nil {
		fmt.Printf("  ❌ Graph Stream 失败: %v\n", err)
		return
	}
	defer graphStream.Close()

	fmt.Print("  [Graph Stream] ")
	for {
		chunk, err := graphStream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\n  ❌ 接收失败: %v\n", err)
			return
		}
		fmt.Print(chunk.Content)
	}
	fmt.Println()
	fmt.Println()

	// ========== 4. 流式核心概念 ==========
	fmt.Println("【4】流式核心概念")
	fmt.Println("  Invoke  — 同步调用，等待完整结果返回")
	fmt.Println("  Stream  — 流式调用，返回 StreamReader 逐 chunk 接收")
	fmt.Println("  Collect — 将 StreamReader 收集为完整结果")
	fmt.Println("  Transform — 对 StreamReader 做变换")
	fmt.Println()
	fmt.Println("  StreamReader API:")
	fmt.Println("  • Recv()  — 接收下一个 chunk，io.EOF 表示结束")
	fmt.Println("  • Close() — 关闭流")
	fmt.Println()

	fmt.Println("=== Day 10 完成！===")
	fmt.Println("验证标准: Invoke/Stream 对比成功, Chain 和 Graph 流式输出正确")
	fmt.Println("当前状态: ✅ 流式处理全攻略完成")
}
