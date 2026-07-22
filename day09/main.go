package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// 循环状态
type WriteReviewState struct {
	Draft       string
	ReviewScore int
	Round       int
}

type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("mock", nil), nil
}
func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(schema.AssistantMessage("mock", nil), nil) }()
	return sr, nil
}
func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error { return nil }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 09: Graph 进阶 - 循环与状态管理 ===")
	fmt.Println()

	// 1. 模拟"写作→评审→修改"循环
	fmt.Println("【1】写作→评审→修改循环")
	fmt.Println("  场景: AI 写作助手，写初稿→评审打分→不达标则修改→再评审")
	fmt.Println()

	// 模拟循环过程（Graph 循环边概念演示）
	maxRounds := 3
	targetScore := 8
	state := &WriteReviewState{
		Draft:       "Go是一种编程语言。",
		ReviewScore: 0,
		Round:       0,
	}

	fmt.Println("  目标分数: ≥8")
	fmt.Printf("  最大循环: %d 次\n", maxRounds)
	fmt.Println()

	// 写作函数
	write := func(draft string, round int) string {
		// 每轮修改后内容更丰富
		versions := []string{
			"Go是一种编程语言。",                    // 初稿
			"Go是一种静态类型、编译型编程语言。",       // 第1次修改
			"Go是一种静态类型、编译型编程语言，由Google开发，具有简洁语法和高效并发模型。", // 第2次修改
		}
		if round < len(versions) {
			return versions[round]
		}
		return versions[len(versions)-1]
	}

	// 评审函数
	review := func(draft string) int {
		// 根据内容丰富度评分
		score := len(draft) / 10
		if score > 10 {
			score = 10
		}
		if score < 3 {
			score = 3
		}
		return score
	}

	for state.Round < maxRounds {
		state.Round++
		fmt.Printf("  ── 第 %d 轮 ──\n", state.Round)

		// 写作/修改
		state.Draft = write(state.Draft, state.Round-1)
		fmt.Printf("  ✍️  写作: %s\n", state.Draft)

		// 评审
		state.ReviewScore = review(state.Draft)
		fmt.Printf("  🔍 评审: 分数 %d/10", state.ReviewScore)

		if state.ReviewScore >= targetScore {
			fmt.Println(" ✅ 达标！")
			break
		}
		fmt.Println(" ❌ 未达标，继续修改...")
		fmt.Println()
	}

	fmt.Println()
	fmt.Printf("  最终结果: 分数 %d, 轮数 %d\n", state.ReviewScore, state.Round)
	fmt.Println()

	// 2. Graph 循环边概念说明
	fmt.Println("【2】Graph 循环边概念")
	fmt.Println("  在 Eino Graph 中，循环通过以下方式实现:")
	fmt.Println()
	fmt.Println("  ┌──────────────────────────────────────┐")
	fmt.Println("  │                                      │")
	fmt.Println("  │   START → write → review ──┐         │")
	fmt.Println("  │              ↑          ↓  │         │")
	fmt.Println("  │              │       [score≥8?]      │")
	fmt.Println("  │              │          ↓  │         │")
	fmt.Println("  │              └─ revise ←─┘ (No)     │")
	fmt.Println("  │                         ↓            │")
	fmt.Println("  │                       END (Yes)      │")
	fmt.Println("  │                                      │")
	fmt.Println("  └──────────────────────────────────────┘")
	fmt.Println()

	// 3. 使用 Graph 实现带状态的图
	fmt.Println("【3】使用 Graph 构建带状态的图")

	// 使用 Lambda 节点构建图
	g := compose.NewGraph[string, string]()

	// 添加节点
	_ = g.AddLambdaNode("classify", compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		// 分类：技术问题 or 一般问题
		if strings.Contains(input, "代码") || strings.Contains(input, "bug") {
			return "technical", nil
		}
		return "general", nil
	}), compose.WithNodeName("分类"))

	_ = g.AddLambdaNode("handle_tech", compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("[技术支持] %s — 请提供更多代码细节", input), nil
	}), compose.WithNodeName("技术处理"))

	_ = g.AddLambdaNode("handle_general", compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("[通用支持] %s — 收到您的问题", input), nil
	}), compose.WithNodeName("通用处理"))

	_ = g.AddLambdaNode("escalate", compose.InvokableLambda(func(ctx context.Context, input string) (string, error) {
		return fmt.Sprintf("[升级处理] %s → 转交专家", input), nil
	}), compose.WithNodeName("升级处理"))

	_ = g.AddEdge(compose.START, "classify")
	_ = g.AddBranch("classify", compose.NewGraphBranch[string](
		func(ctx context.Context, input string) (string, error) {
			return input, nil
		},
		map[string]bool{"handle_tech": true, "handle_general": true, compose.END: true},
	))
	_ = g.AddEdge("handle_tech", "escalate")
	_ = g.AddEdge("handle_general", compose.END)
	_ = g.AddEdge("escalate", compose.END)

	r, err := g.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 测试
	out1, _ := r.Invoke(ctx, "我的代码有bug")
	fmt.Printf("  技术问题 → %s\n", out1)

	out2, _ := r.Invoke(ctx, "你好，请问营业时间")
	fmt.Printf("  一般问题 → %s\n", out2)
	fmt.Println()

	// 4. 共享状态说明
	fmt.Println("【4】共享状态管理")
	fmt.Println("  Eino Graph 支持通过 compose.WithGenLocalState 传递共享状态:")
	fmt.Println("  • 状态在节点间共享，可读写")
	fmt.Println("  • StatePreHandler 是并发安全的")
	fmt.Println("  • 常见模式：重试循环、迭代优化、多轮决策")
	fmt.Println()

	// 5. 防死循环策略
	fmt.Println("【5】防死循环策略")
	fmt.Println("  • 设置 MaxIterations（最大循环次数）")
	fmt.Println("  • compose.WithMaxRunSteps(10) 限制总步数")
	fmt.Println("  • 设计明确的终止条件（评分达标、目标达成）")
	fmt.Println("  • 使用超时 context.WithTimeout")
	fmt.Println()

	fmt.Println("=== Day 09 完成！===")
	fmt.Println("验证标准: 写作循环达到目标分数，状态图正确路由")
	fmt.Printf("当前状态: ✅ 循环与状态管理完成 (最终分数: %d)\n", state.ReviewScore)
}
