package main

import (
	"context"
	"fmt"
	"time"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	// 模拟搜索结果
	results := map[string]string{
		"goroutine": "Goroutine 是 Go 语言中的轻量级线程，由 Go 运行时管理。创建一个 goroutine 只需 go func(){}()。",
		"channel":   "Channel 是 goroutine 间通信的管道，通过 make(chan T) 创建，支持发送和接收操作。",
		"eino":      "Eino 是 CloudWeGo 推出的 Go AI Agent 框架，提供组件化、编排和 ADK 能力。",
	}
	if result, ok := results[input.Query]; ok {
		return result, nil
	}
	return fmt.Sprintf("未找到关于 '%s' 的结果", input.Query), nil
}

type CalculatorInput struct {
	Expression string  `json:"expression" jsonschema_description:"数学表达式，如 '2+3'"`
	A          float64 `json:"a" jsonschema_description:"第一个操作数"`
	B          float64 `json:"b" jsonschema_description:"第二个操作数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	// 简单计算：仅支持加法示例
	result := input.A + input.B
	return fmt.Sprintf(`{"expression": "%s", "result": %.0f}`, input.Expression, result), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 15: ReAct Agent 深入 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	// 提示: cm, err := llm.NewChatModel(ctx)
	//       if err != nil { fmt.Printf("❌ 创建失败: %v\n", err); return }
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	// TODO: 使用 utils.InferTool 创建 search 和 calculator 工具
	// 提示: searchTool, _ := utils.InferTool("search", "搜索信息", SearchInput{}, SearchFunc)
	//       calcTool, _ := utils.InferTool("calculator", "执行数学计算", CalculatorInput{}, CalculatorFunc)
	//       tools := []tool.BaseTool{searchTool, calcTool}
	fmt.Println("  ⚠️  请完成 TODO: 创建工具")
	fmt.Println()

	// 3. 创建 ChatModelAgent（ReAct Agent）
	fmt.Println("【3】创建 ChatModelAgent")
	// TODO: 使用 adk.NewChatModelAgent 创建 Agent
	// 提示:
	//   agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name:        "react_assistant",
	//       Description: "一个可以搜索信息和做计算的助手",
	//       Instruction: "你是一个智能助手。当需要查找信息时使用 search 工具，当需要计算时使用 calculator 工具。先用工具获取信息，再综合回答。",
	//       Model:       cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{
	//               Tools: tools,
	//           },
	//       },
	//       MaxIterations: 5,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModelAgent")
	fmt.Println()

	// 4. 使用 Runner 运行 Agent
	fmt.Println("【4】使用 Runner 运行 Agent")
	// TODO: 创建 Runner 并查询
	// 提示:
	//   runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	//   iter := runner.Query(ctx, "Go 语言的 goroutine 是什么？它和普通线程有什么区别？")
	//   for {
	//       event, ok := iter.Next()
	//       if !ok { break }
	//       if event.Err != nil { fmt.Printf("  ❌ 事件错误: %v\n", event.Err); continue }
	//       if event.Action != nil {
	//           if event.Action.Exit { fmt.Println("  ✅ Agent 正常退出") }
	//       }
	//       if event.Output != nil && event.Output.MessageOutput != nil {
	//           msg, _ := event.Output.MessageOutput.GetMessage()
	//           if msg != nil && msg.Content != "" {
	//               role := event.Output.MessageOutput.Role
	//               fmt.Printf("  [%s] %s\n", role, msg.Content)
	//           }
	//       }
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 运行 Agent 并处理事件")
	fmt.Println()

	// 5. MaxIterations 演示
	fmt.Println("【5】MaxIterations 演示")
	fmt.Println("  MaxIterations 限制 Agent 的最大推理迭代次数")
	fmt.Println("  默认值为 20，超出限制 Agent 会返回错误")
	fmt.Println("  可以通过 ChatModelAgentConfig.MaxIterations 设置")
	fmt.Println("  建议: 简单任务设 3-5，复杂任务设 10-20")
	fmt.Println()

	// 6. ReAct 循环流程说明
	fmt.Println("【6】ReAct 循环流程说明")
	fmt.Println("  1️⃣  用户提问 → Agent 接收输入")
	fmt.Println("  2️⃣  Agent 思考 → 决定是否调用工具")
	fmt.Println("  3️⃣  工具执行 → 返回结果")
	fmt.Println("  4️⃣  Agent 观察 → 综合结果思考下一步")
	fmt.Println("  5️⃣  循环 2-4 直到 Agent 认为可以回答")
	fmt.Println("  6️⃣  Agent 输出最终回复")
	fmt.Println()

	fmt.Println("=== Day 15 完成！===")
	fmt.Println("验证标准: Agent 创建成功, ReAct 循环执行, 工具被调用")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = time.Now
	_ = compose.ToolsNodeConfig{}
	_ = schema.UserMessage
}
