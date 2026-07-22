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

	// ========== 1. 线性图：Start → Prompt → Model → End ==========
	fmt.Println("【1】线性图：PromptTemplate → ChatModel")
	// TODO: 创建 Graph，添加 PromptTemplate 和 ChatModel 节点，编译并调用
	// 提示:
	//   g := compose.NewGraph[map[string]any, *schema.Message]()
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个{role}。"),
	//       schema.UserMessage("{question}"),
	//   )
	//   cm, err := llm.NewChatModel(ctx)
	//   g.AddChatTemplateNode("prompt", tmpl)
	//   g.AddChatModelNode("model", cm)
	//   g.AddEdge(compose.START, "prompt")
	//   g.AddEdge("prompt", "model")
	//   g.AddEdge("model", compose.END)
	//   r, err := g.Compile(ctx)
	//   out, err := r.Invoke(ctx, map[string]any{"role": "Go 专家", "question": "什么是 goroutine？"})
	fmt.Println("  ⚠️  请完成 TODO: 构建线性图并调用")
	fmt.Println()

	// ========== 2. 条件分支图：classify → handle_long / handle_short ==========
	fmt.Println("【2】条件分支图：根据输入长度路由")
	// TODO: 创建带条件分支的 Graph
	// 提示:
	//   g2 := compose.NewGraph[string, string]()
	//   g2.AddLambdaNode("classify", compose.InvokableLambda(
	//       func(ctx context.Context, input string) (string, error) { return input, nil },
	//   ))
	//   g2.AddLambdaNode("handle_long", compose.InvokableLambda(
	//       func(ctx context.Context, input string) (string, error) {
	//           return fmt.Sprintf("[长文本处理] %s...", input[:20]), nil
	//       },
	//   ))
	//   g2.AddLambdaNode("handle_short", compose.InvokableLambda(
	//       func(ctx context.Context, input string) (string, error) {
	//           return fmt.Sprintf("[短文本处理] %s", input), nil
	//       },
	//   ))
	//   branch := compose.NewGraphBranch[string](
	//       func(ctx context.Context, input string) (string, error) {
	//           if len(input) > 20 { return "handle_long", nil }
	//           return "handle_short", nil
	//       },
	//       map[string]bool{"handle_long": true, "handle_short": true},
	//   )
	//   g2.AddEdge(compose.START, "classify")
	//   g2.AddBranch("classify", branch)
	//   g2.AddEdge("handle_long", compose.END)
	//   g2.AddEdge("handle_short", compose.END)
	fmt.Println("  ⚠️  请完成 TODO: 构建条件分支图")
	fmt.Println()

	// ========== 3. 用 Graph 重新实现 Day07 的 Chain ==========
	fmt.Println("【3】用 Graph 重新实现 Chain")
	// TODO: 用 Graph 实现 Prompt → Model → Lambda 后处理
	// 提示:
	//   g3 := compose.NewGraph[map[string]any, string]()
	//   g3.AddChatTemplateNode("prompt", tmpl)
	//   g3.AddChatModelNode("model", cm)
	//   g3.AddLambdaNode("format", compose.InvokableLambda(
	//       func(ctx context.Context, msg *schema.Message) (string, error) {
	//           return strings.TrimSpace(msg.Content), nil
	//       },
	//   ))
	//   g3.AddEdge(compose.START, "prompt")
	//   g3.AddEdge("prompt", "model")
	//   g3.AddEdge("model", "format")
	//   g3.AddEdge("format", compose.END)
	fmt.Println("  ⚠️  请完成 TODO: 用 Graph 实现 Chain 功能")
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
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.TrimSpace
}
