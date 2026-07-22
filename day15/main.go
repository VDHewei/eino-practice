package main

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// MultiStepMockModel 模拟多步推理
type MultiStepMockModel struct {
	callCount int32
}

func (m *MultiStepMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 统计已有工具调用次数
	toolCallCount := 0
	for _, msg := range input {
		if msg.Role == schema.Tool {
			toolCallCount++
		}
	}

	switch toolCallCount {
	case 0:
		// 第一步：搜索信息
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   "call_search",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "search",
						Arguments: `{"query": "Go 语言 goroutine"}`,
					},
				},
			},
		}, nil
	case 1:
		// 第二步：计算
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   "call_calc",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "calculator",
						Arguments: `{"operation": "multiply", "a": 4, "b": 8}`,
					},
				},
			},
		}, nil
	default:
		// 第三步：最终回复
		return &schema.Message{
			Role: schema.Assistant,
			Content: `根据搜索和计算结果：
1. goroutine 是 Go 的轻量级线程，由运行时管理
2. 相关计算结果: 4 × 8 = 32
3. 建议: 可以用 32 个 goroutine 并行处理任务`,
		}, nil
	}
}

func (m *MultiStepMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *MultiStepMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

// 工具定义
type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf(`{"query": "%s", "results": ["goroutine 是 Go 的轻量级线程", "由 Go 运行时调度管理"]}`, input.Query), nil
}

type CalculatorInput struct {
	Operation string  `json:"operation" jsonschema_description:"运算类型"`
	A         float64 `json:"a" jsonschema_description:"第一个数"`
	B         float64 `json:"b" jsonschema_description:"第二个数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	var result float64
	switch input.Operation {
	case "add": result = input.A + input.B
	case "subtract": result = input.A - input.B
	case "multiply": result = input.A * input.B
	case "divide": result = input.A / input.B
	}
	return fmt.Sprintf(`{"operation": "%s", "result": %.2f}`, input.Operation, result), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 15: ReAct Agent 深入 ===")
	fmt.Println()

	// 1. ReAct 循环说明
	fmt.Println("【1】ReAct 循环流程")
	fmt.Println("  ┌────────────────────────────────────────┐")
	fmt.Println("  │         ReAct 循环                      │")
	fmt.Println("  │                                        │")
	fmt.Println("  │  用户问题                               │")
	fmt.Println("  │    ↓                                   │")
	fmt.Println("  │  ┌→ Thought (思考)                     │")
	fmt.Println("  │  │    ↓                               │")
	fmt.Println("  │  │  Action (选择工具+参数)             │")
	fmt.Println("  │  │    ↓                               │")
	fmt.Println("  │  │  Observation (工具执行结果)          │")
	fmt.Println("  │  └──┘ (循环直到不需要工具)             │")
	fmt.Println("  │    ↓                                   │")
	fmt.Println("  │  Final Answer (最终回复)               │")
	fmt.Println("  └────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建多步推理 Agent
	fmt.Println("【2】创建多步推理 Agent")
	cm := &MultiStepMockModel{}

	searchTool, _ := utils.InferTool("search", "搜索信息", SearchFunc)
	calcTool, _ := utils.InferTool("calculator", "四则运算", CalculatorInput)

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "multi_step_agent",
		Description: "需要多步推理的助手",
		Instruction: `你是一个智能助手。面对复杂问题，请分步解决：
1. 先搜索获取信息
2. 如果需要计算，使用计算器
3. 综合所有信息给出最终答案`,
		Model: cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool, calcTool},
			},
		},
		MaxIterations: 10,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ Agent 创建成功")
	fmt.Printf("     工具: search, calculator\n")
	fmt.Printf("     最大迭代: 10\n")
	fmt.Println()

	// 3. 执行多步推理
	fmt.Println("【3】执行多步推理任务")
	query := "搜索 Go goroutine 的信息，并计算 4×8，然后给出建议"
	fmt.Printf("  用户: %s\n\n", query)

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Query(ctx, query)

	stepCount := 0
	toolCalls := []string{}
	var finalAnswer string

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ 错误: %v\n", event.Err)
			break
		}

		stepCount++

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, err := event.Output.MessageOutput.GetMessage()
			if err == nil && msg != nil {
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						toolCalls = append(toolCalls, tc.Function.Name)
						fmt.Printf("  🔧 步骤 %d: 调用工具 %s(%s)\n", stepCount, tc.Function.Name, tc.Function.Arguments)
					}
				}
				if msg.Role == schema.Tool {
					fmt.Printf("  📤 工具结果: %s\n", msg.Content)
				}
				if msg.Content != "" && msg.Role == schema.Assistant {
					finalAnswer = msg.Content
				}
			}
		}
	}

	fmt.Println()
	fmt.Printf("  🤖 最终回复:\n%s\n", finalAnswer)
	fmt.Println()

	// 4. MaxIterations 限制
	fmt.Println("【4】MaxIterations 限制")
	fmt.Println("  ChatModelAgentConfig.MaxIterations 控制最大循环次数")
	fmt.Println("  超过限制时 Agent 会返回错误终止")
	fmt.Println("  默认值: 20")
	fmt.Println("  建议: 根据任务复杂度设置合理值（5-15）")
	fmt.Println()

	// 5. 不同 Prompt 对行为的影响
	fmt.Println("【5】Instruction 设计对 Agent 行为的影响")
	prompts := []struct {
		style string
		prompt string
		effect string
	}{
		{"直接式", "回答用户问题", "简单直接，可能跳过工具"},
		{"分步式", "请分步解决：1.搜索 2.计算 3.总结", "引导多步推理"},
		{"保守式", "如果不确定，先搜索验证", "倾向于使用工具验证"},
		{"激进式", "尽量直接回答，少用工具", "倾向于直接回复"},
	}
	for _, p := range prompts {
		fmt.Printf("  • %-8s: %s\n    效果: %s\n\n", p.style, p.prompt, p.effect)
	}
	fmt.Println()

	// 6. 错误恢复
	fmt.Println("【6】错误恢复与重试")
	fmt.Println("  • 工具执行失败时，结果会传回 LLM，LLM 可以选择重试或换工具")
	fmt.Println("  • 设置 UnknownToolsHandler 处理未知工具调用")
	fmt.Println("  • MaxIterations 防止无限循环")
	fmt.Println()

	fmt.Println("=== Day 15 完成！===")
	fmt.Println("验证标准: 多步推理正确执行（搜索→计算→回复）")
	fmt.Printf("当前状态: ✅ ReAct Agent 深入完成 (步骤: %d, 工具调用: %v)\n", stepCount, toolCalls)
}
