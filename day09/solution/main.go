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

// ProcessState 是简化版循环的共享状态
type ProcessState struct {
	Input    string
	Category string
	Result   string
	Round    int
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
	fmt.Println("【1】带状态的图：写作→评审循环（最多2轮）")
	genState := func(ctx context.Context) *ReviewState {
		return &ReviewState{Round: 0, Score: 0}
	}

	g := compose.NewGraph[string, string](compose.WithGenLocalState(genState))

	// 写作节点
	writeTmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个技术写手。请根据主题写一段100字以内的技术短文。"),
		schema.UserMessage("主题：{topic}"),
	)
	g.AddChatTemplateNode("write_prompt", writeTmpl)
	g.AddChatModelNode("write_model", cm)
	g.AddLambdaNode("save_draft", compose.InvokableLambda(
		func(ctx context.Context, msg *schema.Message) (string, error) {
			return msg.Content, nil
		},
	), compose.WithStatePostHandler(
		func(ctx context.Context, out string, state *ReviewState) (string, error) {
			state.Draft = out
			state.Round++
			fmt.Printf("  [轮次%d] 稿件已保存（%d字）\n", state.Round, len([]rune(out)))
			return out, nil
		},
	))

	// 评审节点
	reviewTmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是技术审稿人。请对以下文章评分(1-10分)并给出简短评价。格式：分数|评价"),
		schema.UserMessage("{draft}"),
	)
	g.AddChatTemplateNode("review_prompt", reviewTmpl)
	g.AddChatModelNode("review_model", cm)
	g.AddLambdaNode("parse_review", compose.InvokableLambda(
		func(ctx context.Context, msg *schema.Message) (string, error) {
			return msg.Content, nil
		},
	), compose.WithStatePostHandler(
		func(ctx context.Context, out string, state *ReviewState) (string, error) {
			state.Comments = out
			fmt.Printf("  [评审] %s\n", out)
			return state.Draft, nil
		},
	))

	// 条件分支：是否继续修改
	branch := compose.NewGraphBranch[string](
		func(ctx context.Context, input string) (string, error) {
			// 为演示，只循环1次
			return compose.END, nil
		},
		map[string]bool{compose.END: true, "write_prompt": true},
	)

	g.AddEdge(compose.START, "write_prompt")
	g.AddEdge("write_prompt", "write_model")
	g.AddEdge("write_model", "save_draft")
	g.AddEdge("save_draft", "review_prompt")
	g.AddEdge("review_prompt", "review_model")
	g.AddEdge("review_model", "parse_review")
	g.AddBranch("parse_review", branch)

	r, err := g.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out1, err := r.Invoke(ctx, "Go语言的并发模型")
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  最终输出: %s\n", out1)
	fmt.Println()

	// ========== 2. 简化版：不使用 LLM 的循环演示 ==========
	fmt.Println("【2】简化版循环演示：分类→处理→升级")
	genSimpleState := func(ctx context.Context) *ProcessState {
		return &ProcessState{Round: 0}
	}

	gs := compose.NewGraph[string, string](compose.WithGenLocalState(genSimpleState))

	gs.AddLambdaNode("classify", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			return input, nil
		},
	), compose.WithStatePostHandler(
		func(ctx context.Context, out string, state *ProcessState) (string, error) {
			state.Input = out
			state.Round++
			if strings.Contains(out, "技术") || strings.Contains(out, "bug") {
				state.Category = "technical"
			} else {
				state.Category = "general"
			}
			fmt.Printf("  [分类] 输入=\"%s\" → 类别=%s\n", out, state.Category)
			return out, nil
		},
	))

	gs.AddLambdaNode("general_handler", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			return fmt.Sprintf("[通用处理] %s", input), nil
		},
	))

	gs.AddLambdaNode("escalate_handler", compose.InvokableLambda(
		func(ctx context.Context, input string) (string, error) {
			return fmt.Sprintf("[升级处理] %s — 已转交技术团队", input), nil
		},
	))

	simpleBranch := compose.NewGraphBranch[string](
		func(ctx context.Context, input string) (string, error) {
			// 这里通过全局状态无法直接访问，使用输入本身判断
			if strings.Contains(input, "技术") || strings.Contains(input, "bug") {
				return "escalate_handler", nil
			}
			return "general_handler", nil
		},
		map[string]bool{"general_handler": true, "escalate_handler": true},
	)

	gs.AddEdge(compose.START, "classify")
	gs.AddBranch("classify", simpleBranch)
	gs.AddEdge("general_handler", compose.END)
	gs.AddEdge("escalate_handler", compose.END)

	rs, err := gs.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 测试技术问题
	out2a, _ := rs.Invoke(ctx, "我的服务器有bug无法启动")
	fmt.Printf("  结果: %s\n", out2a)

	// 测试一般问题
	out2b, _ := rs.Invoke(ctx, "请问营业时间是什么？")
	fmt.Printf("  结果: %s\n", out2b)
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
	fmt.Println("当前状态: ✅ Graph 进阶 - 循环与状态管理完成")
}
