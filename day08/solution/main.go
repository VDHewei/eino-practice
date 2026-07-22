package main

import (
	"context"
	"fmt"
	"strings"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 08: Graph 编排基础 ===")
	fmt.Println()

	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// ========== 1. 线性图：Start → Prompt → Model → End ==========
	fmt.Println("【1】线性图：PromptTemplate → ChatModel")
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}。"),
		schema.UserMessage("{question}"),
	)

	g1 := compose.NewGraph[map[string]any, *schema.Message]()
	g1.AddChatTemplateNode("prompt", tmpl)
	g1.AddChatModelNode("model", cm)
	g1.AddEdge(compose.START, "prompt")
	g1.AddEdge("prompt", "model")
	g1.AddEdge("model", compose.END)

	r1, err := g1.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out1, err := r1.Invoke(ctx, map[string]any{
		"role":     "Go 专家",
		"question": "什么是 goroutine？",
	})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  输入: {role: \"Go 专家\", question: \"什么是 goroutine？\"}\n")
	fmt.Printf("  输出: %s\n", out1.Content)
	fmt.Println()

	// ========== 2. 条件分支图：classify → handle_long / handle_short ==========
	fmt.Println("【2】条件分支图：根据输入长度路由")
	g2 := compose.NewGraph[string, string]()
	g2.AddLambdaNode("classify", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			fmt.Printf("  [分类] 输入长度=%d\n", len(input))
			return input, nil
		},
	))
	g2.AddLambdaNode("handle_long", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			preview := input
			if len(preview) > 20 {
				preview = preview[:20]
			}
			return fmt.Sprintf("[长文本处理] %s...", preview), nil
		},
	))
	g2.AddLambdaNode("handle_short", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			return fmt.Sprintf("[短文本处理] %s", input), nil
		},
	))

	branch := compose.NewGraphBranch[string](
		func(ctx context.Context, input string) (string, error) {
			if len([]rune(input)) > 20 {
				return "handle_long", nil
			}
			return "handle_short", nil
		},
		map[string]bool{"handle_long": true, "handle_short": true},
	)

	g2.AddEdge(compose.START, "classify")
	g2.AddBranch("classify", branch)
	g2.AddEdge("handle_long", compose.END)
	g2.AddEdge("handle_short", compose.END)

	r2, err := g2.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 测试短文本
	out2a, _ := r2.Invoke(ctx, "你好世界")
	fmt.Printf("  输入: \"你好世界\" → %s\n", out2a)

	// 测试长文本
	longInput := "这是一段很长的文本，用来测试条件分支是否正确路由到长文本处理节点"
	out2b, _ := r2.Invoke(ctx, longInput)
	fmt.Printf("  输入: \"这是一段很长的文本...\" → %s\n", out2b)
	fmt.Println()

	// ========== 3. 用 Graph 重新实现 Day07 的 Chain ==========
	fmt.Println("【3】用 Graph 重新实现 Chain")
	g3 := compose.NewGraph[map[string]any, string]()
	g3.AddChatTemplateNode("prompt", tmpl)
	g3.AddChatModelNode("model", cm)
	g3.AddLambdaNode("format", compose.InvokableLambda(
		func(ctx context.Context, msg *schema.Message) (string, error) {
			return strings.TrimSpace(msg.Content), nil
		},
	))
	g3.AddEdge(compose.START, "prompt")
	g3.AddEdge("prompt", "model")
	g3.AddEdge("model", "format")
	g3.AddEdge("format", compose.END)

	r3, err := g3.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out3, err := r3.Invoke(ctx, map[string]any{
		"role":     "翻译助手",
		"question": "Hello World",
	})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  输入: {role: \"翻译助手\", question: \"Hello World\"}\n")
	fmt.Printf("  输出: %s\n", out3)
	fmt.Println()

	// ========== 4. Graph API 说明 ==========
	fmt.Println("【4】Graph API 说明")
	fmt.Println("  compose.NewGraph[I, O]()           — 创建图")
	fmt.Println("  g.AddChatTemplateNode(key, tmpl)   — 添加模板节点")
	fmt.Println("  g.AddChatModelNode(key, model)     — 添加模型节点")
	fmt.Println("  g.AddLambdaNode(key, lambda)       — 添加 Lambda 节点")
	fmt.Println("  g.AddRetrieverNode(key, retriever) — 添加检索节点")
	fmt.Println("  g.AddToolsNode(key, toolsNode)     — 添加工具节点")
	fmt.Println("  g.AddEdge(from, to)                — 添加边")
	fmt.Println("  g.AddBranch(from, branch)          — 添加条件分支")
	fmt.Println("  g.Compile(ctx)                     — 编译为可执行图")
	fmt.Println("  r.Invoke(ctx, input)               — 同步调用")
	fmt.Println("  r.Stream(ctx, input)               — 流式调用")
	fmt.Println()

	fmt.Println("=== Day 08 完成！===")
	fmt.Println("验证标准: 线性图、条件分支图、Graph 实现 Chain 全部运行成功")
	fmt.Println("当前状态: ✅ Graph 编排基础完成")
}
