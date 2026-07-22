package main

import (
	"context"
	"fmt"
	"io"
	"strings"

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

	// ========== 1. Invoke vs Stream 对比 ==========
	fmt.Println("【1】Invoke vs Stream 对比")
	messages := []*schema.Message{
		{Role: schema.System, Content: "你是一个Go语言助手，用简洁的中文回答。"},
		{Role: schema.User, Content: "用一句话介绍Go的channel"},
	}
	_ = messages

	// TODO: 调用 cm.Generate 进行同步调用
	// 提示:
	//   resp, err := cm.Generate(ctx, messages)
	//   fmt.Printf("  [Invoke] %s\n", resp.Content)
	fmt.Println("  ⚠️  请完成 TODO: 调用 cm.Generate(ctx, messages)")

	// TODO: 调用 cm.Stream 进行流式调用
	// 提示:
	//   stream, err := cm.Stream(ctx, messages)
	//   defer stream.Close()
	//   fmt.Print("  [Stream] ")
	//   chunkCount := 0
	//   for {
	//       chunk, err := stream.Recv()
	//       if err == io.EOF { break }
	//       fmt.Print(chunk.Content)
	//       chunkCount++
	//   }
	//   fmt.Printf("\n  (共 %d 个 chunk)\n", chunkCount)
	fmt.Println("  ⚠️  请完成 TODO: 调用 cm.Stream(ctx, messages)")
	fmt.Println()

	// ========== 2. Chain 中的流式处理 ==========
	fmt.Println("【2】Chain 中的流式处理")
	// TODO: 创建 Chain 并分别用 Invoke 和 Stream 调用
	// 提示:
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个{role}。"),
	//       schema.UserMessage("{question}"),
	//   )
	//   chain := compose.NewChain[map[string]any, *schema.Message]()
	//   chain.AppendChatTemplate(tmpl).AppendChatModel(cm)
	//   r, err := chain.Compile(ctx)
	//   // Invoke
	//   out, err := r.Invoke(ctx, map[string]any{"role": "Go 专家", "question": "什么是context？"})
	//   fmt.Printf("  [Chain Invoke] %s\n", out.Content)
	//   // Stream
	//   stream, err := r.Stream(ctx, map[string]any{"role": "Go 专家", "question": "什么是context？"})
	//   defer stream.Close()
	//   fmt.Print("  [Chain Stream] ")
	//   for { chunk, err := stream.Recv(); if err == io.EOF { break }; fmt.Print(chunk.Content) }
	fmt.Println("  ⚠️  请完成 TODO: 创建 Chain 并测试流式")
	fmt.Println()

	// ========== 3. Graph 中的流式处理 ==========
	fmt.Println("【3】Graph 中的流式处理")
	// TODO: 创建 Graph 并用 Stream 调用
	// 提示:
	//   g := compose.NewGraph[map[string]any, *schema.Message]()
	//   g.AddChatTemplateNode("prompt", tmpl)
	//   g.AddChatModelNode("model", cm)
	//   g.AddEdge(compose.START, "prompt")
	//   g.AddEdge("prompt", "model")
	//   g.AddEdge("model", compose.END)
	//   r, err := g.Compile(ctx)
	//   stream, err := r.Stream(ctx, map[string]any{...})
	fmt.Println("  ⚠️  请完成 TODO: 创建 Graph 并测试流式")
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
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = io.EOF
	_ = prompt.FromMessages
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.TrimSpace
	_ = cm
}
