package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var userContent string
	for _, msg := range input {
		if msg.Role == schema.User {
			userContent = msg.Content
		}
	}
	return schema.AssistantMessage(fmt.Sprintf("[Chain 输出] 已处理: %s", userContent), nil), nil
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

	fmt.Println("=== Eino 学习课程 Day 07: Chain 编排入门 ===")
	fmt.Println()

	// 1. 最简单的 Chain: Template → Model
	fmt.Println("【1】简单 Chain: PromptTemplate → ChatModel")
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}。"),
		schema.UserMessage("{question}"),
	)
	cm := &MockChatModel{}

	chain1 := compose.NewChain[map[string]any, *schema.Message]()
	chain1.
		AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
		AppendChatModel(cm, compose.WithNodeName("model"))

	r1, err := chain1.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out1, err := r1.Invoke(ctx, map[string]any{
		"role":     "Go 专家",
		"question": "什么是 interface？",
	})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  输入: {role: \"Go 专家\", question: \"什么是 interface？\"}\n")
	fmt.Printf("  输出: %s\n", out1.Content)
	fmt.Println()

	// 2. Chain + Lambda: Template → Model → Lambda (后处理)
	fmt.Println("【2】Chain + Lambda: Template → Model → Lambda")
	chain2 := compose.NewChain[map[string]any, string]()
	chain2.
		AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
		AppendChatModel(cm, compose.WithNodeName("model")).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (string, error) {
			// 后处理：提取内容并添加标记
			return fmt.Sprintf("【处理后】%s", msg.Content), nil
		}), compose.WithNodeName("postprocess"))

	r2, err := chain2.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out2, err := r2.Invoke(ctx, map[string]any{
		"role":     "翻译助手",
		"question": "Hello World",
	})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  输入: {role: \"翻译助手\", question: \"Hello World\"}\n")
	fmt.Printf("  输出: %s\n", out2)
	fmt.Println()

	// 3. Chain + Branch: 根据条件选择不同路径
	fmt.Println("【3】Chain + Branch: 条件分支")
	chain3 := compose.NewChain[map[string]any, string]()
	chain3.
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {
			fmt.Printf("  [预处理] input=%v\n", input)
			return input, nil
		}), compose.WithNodeName("preprocess")).
		AppendBranch(compose.NewChainBranch[map[string]any](func(ctx context.Context, input map[string]any) (string, error) {
			lang, _ := input["lang"].(string)
			if lang == "en" {
				return "english", nil
			}
			return "chinese", nil
		}).
			AddLambda("english", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
				return "English path: Hello!", nil
			})).
			AddLambda("chinese", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (string, error) {
				return "中文路径: 你好！", nil
			})))

	r3, err := chain3.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 测试英文路径
	out3a, _ := r3.Invoke(ctx, map[string]any{"lang": "en", "text": "hello"})
	fmt.Printf("  输入 lang=en → 输出: %s\n", out3a)

	// 测试中文路径
	out3b, _ := r3.Invoke(ctx, map[string]any{"lang": "zh", "text": "你好"})
	fmt.Printf("  输入 lang=zh → 输出: %s\n", out3b)
	fmt.Println()

	// 4. 摘要链演示
	fmt.Println("【4】摘要链示例")
	summaryTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage("请将以下文本总结为一句话："),
		schema.UserMessage("{text}"),
	)

	summaryChain := compose.NewChain[map[string]any, string]()
	summaryChain.
		AppendChatTemplate(summaryTemplate, compose.WithNodeName("summary_prompt")).
		AppendChatModel(cm, compose.WithNodeName("summary_model")).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (string, error) {
			return strings.ToUpper(msg.Content), nil
		}), compose.WithNodeName("format"))

	r4, err := summaryChain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	longText := "Go 语言是一种静态类型、编译型的编程语言，由 Google 开发。它具有简洁的语法、高效的并发模型和快速的编译速度。"
	out4, _ := r4.Invoke(ctx, map[string]any{"text": longText})
	fmt.Printf("  输入: %s...\n", longText[:50])
	fmt.Printf("  输出: %s\n", out4)
	fmt.Println()

	// 5. Chain API 说明
	fmt.Println("【5】Chain API 说明")
	fmt.Println("  compose.NewChain[I, O]() 创建链")
	fmt.Println("  • AppendChatTemplate(tmpl)   — 添加模板节点")
	fmt.Println("  • AppendChatModel(model)     — 添加模型节点")
	fmt.Println("  • AppendLambda(fn)           — 添加 Lambda 节点")
	fmt.Println("  • AppendBranch(branch)       — 添加分支节点")
	fmt.Println("  • AppendToolsNode(node)      — 添加工具节点")
	fmt.Println("  • AppendPassthrough()        — 透传节点")
	fmt.Println("  • AppendParallel(parallel)   — 并行节点")
	fmt.Println("  .Compile(ctx)                — 编译为可执行链")
	fmt.Println()

	// 6. 编译时类型检查
	fmt.Println("【6】编译时类型检查的优势")
	fmt.Println("  Chain 在 Compile 时会检查:")
	fmt.Println("  • 前一个节点的输出类型 = 后一个节点的输入类型")
	fmt.Println("  • 类型不匹配会在编译时报错，而非运行时")
	fmt.Println("  • 这是 Eino 相比 LangChain 的重要优势")
	fmt.Println()

	fmt.Println("=== Day 07 完成！===")
	fmt.Println("验证标准: 4种 Chain 用法全部运行成功")
	fmt.Println("当前状态: ✅ Chain 编排入门完成")
}
