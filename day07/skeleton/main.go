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

	fmt.Println("=== Eino 学习课程 Day 07: Chain 编排入门 ===")
	fmt.Println()

	// 1. 最简单的 Chain: Template → Model
	fmt.Println("【1】简单 Chain: PromptTemplate → ChatModel")
	// TODO: 创建模板和 ChatModel，构建 Chain
	// 提示:
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个{role}。"),
	//       schema.UserMessage("{question}"),
	//   )
	//   cm, err := llm.NewChatModel(ctx)
	//   chain := compose.NewChain[map[string]any, *schema.Message]()
	//   chain.
	//       AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
	//       AppendChatModel(cm, compose.WithNodeName("model"))
	//   r, err := chain.Compile(ctx)
	//   out, err := r.Invoke(ctx, map[string]any{"role": "Go 专家", "question": "什么是 interface？"})
	fmt.Println("  ⚠️  请完成 TODO: 构建简单 Chain")
	fmt.Println()

	// 2. Chain + Lambda: Template → Model → Lambda (后处理)
	fmt.Println("【2】Chain + Lambda: Template → Model → Lambda")
	// TODO: 在 Chain 末尾添加 Lambda 节点做后处理
	// 提示:
	//   chain2 := compose.NewChain[map[string]any, string]()
	//   chain2.
	//       AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
	//       AppendChatModel(cm, compose.WithNodeName("model")).
	//       AppendLambda(compose.InvokableLambda(
	//           func(ctx context.Context, msg *schema.Message) (string, error) {
	//               return fmt.Sprintf("【处理后】%s", msg.Content), nil
	//           }),
	//           compose.WithNodeName("postprocess")),
	//       )
	fmt.Println("  ⚠️  请完成 TODO: 构建 Chain + Lambda")
	fmt.Println()

	// 3. 摘要链示例
	fmt.Println("【3】摘要链示例")
	// TODO: 构建一个摘要链: SummaryTemplate → ChatModel → FormatLambda
	fmt.Println("  ⚠️  请完成 TODO: 构建摘要链")
	fmt.Println()

	// 4. Chain API 说明
	fmt.Println("【4】Chain API 说明")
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

	// 5. 编译时类型检查
	fmt.Println("【5】编译时类型检查的优势")
	fmt.Println("  Chain 在 Compile 时会检查:")
	fmt.Println("  • 前一个节点的输出类型 = 后一个节点的输入类型")
	fmt.Println("  • 类型不匹配会在编译时报错，而非运行时")
	fmt.Println("  • 这是 Eino 相比 LangChain 的重要优势")
	fmt.Println()

	fmt.Println("=== Day 07 完成！===")
	fmt.Println("验证标准: 3种 Chain 用法全部运行成功")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.TrimSpace
}
