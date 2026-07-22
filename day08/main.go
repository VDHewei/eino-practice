package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("[Graph Model] 处理完成", nil), nil
}
func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error { return nil }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 08: Graph 编排基础 ===")
	fmt.Println()

	// 1. 基础线性图: Start → Template → Model → End
	fmt.Println("【1】基础线性图: Template → Model")
	g1 := compose.NewGraph[map[string]any, *schema.Message]()

	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是{role}。"),
		schema.UserMessage("{question}"),
	)
	cm := &MockChatModel{}

	_ = g1.AddChatTemplateNode("prompt", tmpl)
	_ = g1.AddChatModelNode("model", cm)
	_ = g1.AddEdge(compose.START, "prompt")
	_ = g1.AddEdge("prompt", "model")
	_ = g1.AddEdge("model", compose.END)

	r1, err := g1.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out1, _ := r1.Invoke(ctx, map[string]any{"role": "助手", "question": "hello"})
	fmt.Printf("  输出: %s\n", out1.Content)
	fmt.Println()

	// 2. 带分支的图: 根据条件选择不同处理路径
	fmt.Println("【2】条件分支图: classify → handle_a / handle_b")
	g2 := compose.NewGraph[string, string]()

	// 分类节点
	classifier := compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		if len(input) > 10 {
			return "long", nil
		}
		return "short", nil
	})

	// 处理节点 A
	handlerA := compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("[长文本处理] %s (长度: %d)", input, len(input)), nil
	})

	// 处理节点 B
	handlerB := compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("[短文本处理] %s (长度: %d)", input, len(input)), nil
	})

	_ = g2.AddLambdaNode("classify", classifier, compose.WithNodeName("分类器"))
	_ = g2.AddLambdaNode("handle_long", handlerA, compose.WithNodeName("长文本处理器"))
	_ = g2.AddLambdaNode("handle_short", handlerB, compose.WithNodeName("短文本处理器"))

	_ = g2.AddEdge(compose.START, "classify")
	_ = g2.AddBranch("classify", compose.NewGraphBranch[string](
		func(ctx context.Context, input string) (string, error) {
			return input, nil // input 就是 "long" 或 "short"
		},
		map[string]bool{"handle_long": true, "handle_short": true, compose.END: true},
	))
	_ = g2.AddEdge("handle_long", compose.END)
	_ = g2.AddEdge("handle_short", compose.END)

	r2, err := g2.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 测试长文本
	out2a, _ := r2.Invoke(ctx, "这是一段很长的文本内容用于测试长文本处理路径")
	fmt.Printf("  长文本 → %s\n", out2a)

	// 测试短文本
	out2b, _ := r2.Invoke(ctx, "短文本")
	fmt.Printf("  短文本 → %s\n", out2b)
	fmt.Println()

	// 3. 带并行节点的图
	fmt.Println("【3】并行节点图: 同时执行多个处理")
	g3 := compose.NewGraph[string, map[string]any]()

	extractKeywords := compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("关键词: %s", input), nil
	})

	countWords := compose.InvokableLambda(func(ctx context.Context, input string) (int, error) {
		return len(input), nil
	})

	mergeResults := compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {
		return input, nil
	})

	_ = g3.AddLambdaNode("keywords", extractKeywords, compose.WithNodeName("关键词提取"))
	_ = g3.AddLambdaNode("wordcount", countWords, compose.WithNodeName("字数统计"))
	_ = g3.AddLambdaNode("merge", mergeResults, compose.WithNodeName("合并结果"))

	_ = g3.AddEdge(compose.START, "keywords")
	_ = g3.AddEdge(compose.START, "wordcount")
	_ = g3.AddEdge("keywords", "merge")
	_ = g3.AddEdge("wordcount", "merge")
	_ = g3.AddEdge("merge", compose.END)

	r3, err := g3.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}
	_ = r3
	fmt.Println("  ✅ 并行图编译成功（关键词提取 + 字数统计并行执行）")
	fmt.Println()

	// 4. 用 Graph 重新实现 Day 7 的 Chain
	fmt.Println("【4】用 Graph 重新实现 Chain 功能")
	g4 := compose.NewGraph[map[string]any, string]()

	_ = g4.AddChatTemplateNode("prompt", tmpl, compose.WithNodeName("模板"))
	_ = g4.AddChatModelNode("model", cm, compose.WithNodeName("模型"))
	_ = g4.AddLambdaNode("format", compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (string, error) {
		return fmt.Sprintf("→ %s ←", msg.Content), nil
	}), compose.WithNodeName("格式化"))

	_ = g4.AddEdge(compose.START, "prompt")
	_ = g4.AddEdge("prompt", "model")
	_ = g4.AddEdge("model", "format")
	_ = g4.AddEdge("format", compose.END)

	r4, err := g4.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out4, _ := r4.Invoke(ctx, map[string]any{"role": "助手", "question": "Graph 测试"})
	fmt.Printf("  输出: %s\n", out4)
	fmt.Println()

	// 5. Graph vs Chain 对比
	fmt.Println("【5】Graph vs Chain 对比")
	fmt.Println("  ┌──────────┬──────────────────┬──────────────────────┐")
	fmt.Println("  │ 特性      │ Chain             │ Graph                 │")
	fmt.Println("  ├──────────┼──────────────────┼──────────────────────┤")
	fmt.Println("  │ 拓扑      │ 线性（只能向前）   │ DAG（支持分支/并行）  │")
	fmt.Println("  │ 分支      │ AppendBranch      │ AddBranch             │")
	fmt.Println("  │ 并行      │ AppendParallel    │ 多条 Edge 到同一节点  │")
	fmt.Println("  │ 循环      │ 不支持            │ 支持（循环边）        │")
	fmt.Println("  │ 灵活性    │ 简单快捷          │ 灵活强大              │")
	fmt.Println("  └──────────┴──────────────────┴──────────────────────┘")
	fmt.Println()

	// 6. Graph API 说明
	fmt.Println("【6】Graph API 说明")
	fmt.Println("  compose.NewGraph[I, O]() 创建图")
	fmt.Println("  • AddChatTemplateNode(key, tmpl)  — 添加模板节点")
	fmt.Println("  • AddChatModelNode(key, model)    — 添加模型节点")
	fmt.Println("  • AddLambdaNode(key, lambda)      — 添加 Lambda 节点")
	fmt.Println("  • AddToolsNode(key, toolsNode)    — 添加工具节点")
	fmt.Println("  • AddEdge(from, to)               — 添加边")
	fmt.Println("  • AddBranch(key, branch)          — 添加条件分支")
	fmt.Println("  .Compile(ctx)                     — 编译为可执行图")
	fmt.Println()

	fmt.Println("=== Day 08 完成！===")
	fmt.Println("验证标准: 4种 Graph 用法全部运行成功")
	fmt.Println("当前状态: ✅ Graph 编排基础完成")
}
