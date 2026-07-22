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

// ReviewState 是共享状态，在节点间传递评审信息
type ReviewState struct {
	Draft    string // 当前稿件
	Score    int    // 评审分数 (1-10)
	Comments string // 评审意见
	Round    int    // 当前轮次
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 09: Graph 进阶 - 循环与状态管理 ===")
	fmt.Println()

	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// ========== 1. 带状态的图：写作→评审→修改循环 ==========
	fmt.Println("【1】带状态的图：写作→评审→修改循环")
	// TODO: 使用 WithGenLocalState 创建带共享状态的 Graph
	// 提示:
	//   genState := func(ctx context.Context) *ReviewState {
	//       return &ReviewState{Round: 0, Score: 0}
	//   }
	//   g := compose.NewGraph[string, string](compose.WithGenLocalState(genState))

	// TODO: 添加节点 — write（写作）、review（评审）、revise（修改）
	// 提示:
	//   writeTmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个技术写手。请根据主题写一段200字的技术短文。"),
	//       schema.UserMessage("主题：{topic}"),
	//   )
	//   g.AddChatTemplateNode("write_prompt", writeTmpl)
	//   g.AddChatModelNode("write_model", cm)
	//   g.AddLambdaNode("save_draft", compose.InvokableLambda(
	//       func(ctx context.Context, msg *schema.Message) (string, error) {
	//           return msg.Content, nil
	//       },
	//   ), compose.WithStatePostHandler(
	//       func(ctx context.Context, out string, state *ReviewState) (string, error) {
	//           state.Draft = out
	//           state.Round++
	//           fmt.Printf("  [轮次%d] 稿件已保存（%d字）\n", state.Round, len([]rune(out)))
	//           return out, nil
	//       },
	//   ))
	fmt.Println("  ⚠️  请完成 TODO: 构建带状态的写作图")
	fmt.Println()

	// ========== 2. 简化版：不使用 LLM 的循环演示 ==========
	fmt.Println("【2】简化版循环演示：分类→处理→升级")
	// TODO: 创建带状态的简单循环图
	// 提示:
	//   type ProcessState struct {
	//       Input    string
	//       Category string
	//       Result   string
	//       Round    int
	//   }
	//   genSimpleState := func(ctx context.Context) *ProcessState {
	//       return &ProcessState{Round: 0}
	//   }
	//   gs := compose.NewGraph[string, string](compose.WithGenLocalState(genSimpleState))
	//   gs.AddLambdaNode("classify", compose.InvokableLambda(...),
	//       compose.WithStatePostHandler(...))
	//   gs.AddLambdaNode("general_handler", compose.InvokableLambda(...))
	//   gs.AddLambdaNode("escalate_handler", compose.InvokableLambda(...))
	//   branch := compose.NewGraphBranch[string](...)
	//   gs.AddEdge(compose.START, "classify")
	//   gs.AddBranch("classify", branch)
	//   gs.AddEdge("general_handler", compose.END)
	//   gs.AddEdge("escalate_handler", compose.END)
	fmt.Println("  ⚠️  请完成 TODO: 构建简化版循环图")
	fmt.Println()

	// ========== 3. Graph 循环边概念说明 ==========
	fmt.Println("【3】Graph 循环边概念说明")
	fmt.Println("  循环边允许从后序节点回到前序节点，形成循环")
	fmt.Println("  常见模式：")
	fmt.Println("  • 写作→评审→修改→评审（直到满意）")
	fmt.Println("  • 生成→验证→重新生成（直到通过）")
	fmt.Println("  • 翻译→校对→修正→校对（直到达标）")
	fmt.Println()
	fmt.Println("  防死循环策略：")
	fmt.Println("  • 设置最大循环次数（MaxRound）")
	fmt.Println("  • 使用条件分支控制是否继续循环")
	fmt.Println("  • 在状态中记录轮次并检查")
	fmt.Println()

	// ========== 4. WithGenLocalState 说明 ==========
	fmt.Println("【4】WithGenLocalState 说明")
	fmt.Println("  compose.WithGenLocalState(genStateFunc) 创建带状态的图")
	fmt.Println("  compose.WithStatePreHandler(pre)  在节点执行前处理状态")
	fmt.Println("  compose.WithStatePostHandler(post) 在节点执行后处理状态")
	fmt.Println("  状态在节点间共享，但每次 Invoke 创建新的状态实例")
	fmt.Println()

	fmt.Println("=== Day 09 完成！===")
	fmt.Println("验证标准: 带状态的图正确运行，循环不超过最大轮数")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.TrimSpace
	_ = cm
}
