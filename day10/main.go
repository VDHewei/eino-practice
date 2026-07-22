package main

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type StreamingMockModel struct {
	chunks []string
}

func (m *StreamingMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var content string
	for _, msg := range input {
		if msg.Role == schema.User {
			content = msg.Content
		}
	}
	return schema.AssistantMessage(fmt.Sprintf("完整回复: %s", content), nil), nil
}

func (m *StreamingMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	var userContent string
	for _, msg := range input {
		if msg.Role == schema.User {
			userContent = msg.Content
		}
	}

	sr, sw := schema.Pipe[*schema.Message](0)
	go func() {
		defer sw.Close()
		// 模拟逐字流式输出
		words := strings.Fields(userContent)
		sw.Send(schema.AssistantMessage("流式", nil), nil)
		time.Sleep(10 * time.Millisecond)
		sw.Send(schema.AssistantMessage("回复", nil), nil)
		time.Sleep(10 * time.Millisecond)
		sw.Send(schema.AssistantMessage(": ", nil), nil)
		time.Sleep(10 * time.Millisecond)
		for _, w := range words {
			sw.Send(schema.AssistantMessage(w+" ", nil), nil)
			time.Sleep(10 * time.Millisecond)
		}
	}()

	return sr, nil
}

func (m *StreamingMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 10: 流式处理全攻略 ===")
	fmt.Println()

	cm := &StreamingMockModel{}
	messages := []*schema.Message{
		schema.SystemMessage("你是一个助手"),
		schema.UserMessage("Hello World from Eino"),
	}

	// 1. Invoke vs Stream 对比
	fmt.Println("【1】Invoke（同步）vs Stream（流式）对比")
	fmt.Println()

	// Invoke
	fmt.Println("  ── Invoke（同步调用）──")
	start := time.Now()
	resp, _ := cm.Generate(ctx, messages)
	elapsed := time.Since(start)
	fmt.Printf("  输出: %s\n", resp.Content)
	fmt.Printf("  耗时: %v (一次性返回完整结果)\n", elapsed)
	fmt.Println()

	// Stream
	fmt.Println("  ── Stream（流式调用）──")
	start = time.Now()
	streamResult, _ := cm.Stream(ctx, messages)
	chunkCount := 0
	var fullContent strings.Builder
	fmt.Print("  输出: ")
	for {
		chunk, err := streamResult.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("\n  ❌ 错误: %v\n", err)
			return
		}
		fmt.Print(chunk.Content)
		fullContent.WriteString(chunk.Content)
		chunkCount++
	}
	elapsed = time.Since(start)
	fmt.Printf("\n  耗时: %v (分 %d 个 chunk 返回)\n", elapsed, chunkCount)
	fmt.Println()

	// 2. 流式处理的核心概念
	fmt.Println("【2】流式处理核心概念")
	fmt.Println("  • schema.Pipe[T](bufferSize) — 创建读写管道")
	fmt.Println("    返回 (StreamReader, StreamWriter)")
	fmt.Println("    StreamWriter.Send(item) 写入数据")
	fmt.Println("    StreamReader.Recv() 读取数据")
	fmt.Println("    遇到 io.EOF 表示流结束")
	fmt.Println()
	fmt.Println("  • StreamReader 只能读取一次")
	fmt.Println("  • 需要多次读取时用 schema.Pipe 拷贝流")
	fmt.Println()

	// 3. 在 Chain 中使用流式
	fmt.Println("【3】在 Chain 中使用流式")
	tmpl := prompt.FromMessages(schema.FString,
		schema.UserMessage("{input}"),
	)

	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendChatTemplate(tmpl).
		AppendChatModel(cm)

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// Invoke 模式
	out, _ := r.Invoke(ctx, map[string]any{"input": "Chain Invoke 测试"})
	fmt.Printf("  Chain Invoke: %s\n", out.Content)

	// Stream 模式
	streamOut, err := r.Stream(ctx, map[string]any{"input": "Chain Stream 测试"})
	if err != nil {
		fmt.Printf("  ❌ Stream 失败: %v\n", err)
		return
	}
	fmt.Print("  Chain Stream: ")
	for {
		chunk, err := streamOut.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("  ❌ %v\n", err)
			return
		}
		if chunk != nil {
			fmt.Print(chunk.Content)
		}
	}
	fmt.Println()
	fmt.Println()

	// 4. Collect：流式转同步
	fmt.Println("【4】Collect：流式转同步")
	fmt.Println("  使用 schema.StreamReader 配合手动收集:")
	streamResult2, _ := cm.Stream(ctx, messages)
	var collected strings.Builder
	for {
		chunk, err := streamResult2.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			break
		}
		collected.WriteString(chunk.Content)
	}
	fmt.Printf("  收集结果: %s\n", collected.String())
	fmt.Println()

	// 5. 流式场景下的注意事项
	fmt.Println("【5】流式场景注意事项")
	fmt.Println("  • 跨组件流式传递：内部组件可以非流式，对外暴露流式")
	fmt.Println("  • 流式拷贝：需要同时给 callback 和返回值时用 Pipe 拷贝")
	fmt.Println("  • Token 计数：流式场景下 Token 在最后一个 chunk 或汇总时统计")
	fmt.Println("  • 错误处理：流中途出错需要正确关闭 StreamWriter")
	fmt.Println("  • 资源释放：使用 defer sr.Close() 确保流被正确关闭")
	fmt.Println()

	// 6. 完整流式处理模式
	fmt.Println("【6】完整流式处理模式")
	fmt.Println("  // 创建管道")
	fmt.Println("  sr, sw := schema.Pipe[*schema.Message](0)")
	fmt.Println("  go func() {")
	fmt.Println("    defer sw.Close()                    // 确保关闭")
	fmt.Println("    sw.Send(msg, nil)                   // 发送数据")
	fmt.Println("    if err != nil { sw.Send(err) }      // 错误传递")
	fmt.Println("  }()")
	fmt.Println("  return sr, nil                         // 返回读取端")
	fmt.Println()

	fmt.Println("=== Day 10 完成！===")
	fmt.Println("验证标准: Invoke 和 Stream 都能正确输出")
	fmt.Printf("当前状态: ✅ 流式处理全攻略完成 (Invoke + Stream + Chain Stream)\n")
}
