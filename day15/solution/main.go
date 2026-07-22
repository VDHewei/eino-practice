package main

import (
	"context"
	"fmt"
	"time"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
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
	result := input.A + input.B
	return fmt.Sprintf(`{"expression": "%s", "result": %.0f}`, input.Expression, result), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 15: ReAct Agent 深入 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建失败: %v\n", err)
		return
	}
	cfg := llm.DefaultConfig()
	llm.PrintConfig(cfg)
	fmt.Println()

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	searchTool, _ := utils.InferTool("search", "搜索信息，查找关于某个主题的内容", SearchFunc)
	calcTool, _ := utils.InferTool("calculator", "执行数学计算，如加减乘除", CalculatorFunc)

	tools := []tool.BaseTool{searchTool, calcTool}
	for _, t := range tools {
		info, _ := t.Info(ctx)
		fmt.Printf("  ✅ 工具: %s\n", info.Name)
	}
	fmt.Println()

	// 3. 创建 ChatModelAgent（ReAct Agent）
	fmt.Println("【3】创建 ChatModelAgent")
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "react_assistant",
		Description: "一个可以搜索信息和做计算的助手",
		Instruction: "你是一个智能助手。当需要查找信息时使用 search 工具，当需要计算时使用 calculator 工具。先用工具获取信息，再综合回答。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: tools,
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Agent 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ Agent '%s' 创建成功\n", agent.Name(ctx))
	fmt.Println()

	// 4. 使用 Runner 运行 Agent
	fmt.Println("【4】使用 Runner 运行 Agent")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})

	query := "Go 语言的 goroutine 是什么？它和普通线程有什么区别？"
	fmt.Printf("  用户: %s\n", query)

	iter := runner.Query(ctx, query)
	stepCount := 0
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}

		if event.Err != nil {
			fmt.Printf("  ❌ 事件错误: %v\n", event.Err)
			continue
		}

		if event.Action != nil {
			if event.Action.TransferToAgent != nil {
				fmt.Printf("  🔄 转移到: %s\n", event.Action.TransferToAgent.DestAgentName)
			}
			if event.Action.Exit {
				fmt.Println("  ✅ Agent 正常退出")
			}
		}

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil && msg.Content != "" {
				role := event.Output.MessageOutput.Role
				toolName := event.Output.MessageOutput.ToolName
				if toolName != "" {
					fmt.Printf("  🔧 [%s → %s] %s\n", role, toolName, msg.Content)
				} else {
					fmt.Printf("  💬 [%s] %s\n", role, msg.Content)
				}
				stepCount++
			}
		}
	}
	fmt.Printf("  共 %d 个有效步骤\n", stepCount)
	fmt.Println()

	// 5. MaxIterations 演示
	fmt.Println("【5】MaxIterations 演示")
	fmt.Println("  MaxIterations 限制 Agent 的最大推理迭代次数")
	fmt.Println("  默认值为 20，超出限制 Agent 会返回错误")
	fmt.Println("  可以通过 ChatModelAgentConfig.MaxIterations 设置")
	fmt.Println("  建议: 简单任务设 3-5，复杂任务设 10-20")
	fmt.Println()

	// 6. 多步推理任务
	fmt.Println("【6】多步推理任务：搜索 + 计算")
	agent2, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "multi_step_agent",
		Description: "一个能搜索信息并做计算的助手",
		Instruction: "你是一个智能助手。根据用户需求，先使用 search 工具查找信息，再使用 calculator 工具进行计算。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: tools,
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Agent2 失败: %v\n", err)
		return
	}

	runner2 := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent2})
	query2 := "搜索 goroutine 的信息，然后计算 16 + 16 等于多少"
	fmt.Printf("  用户: %s\n", query2)

	iter2 := runner2.Query(ctx, query2)
	for {
		event, ok := iter2.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ 错误: %v\n", event.Err)
			continue
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil && msg.Content != "" {
				role := event.Output.MessageOutput.Role
				toolName := event.Output.MessageOutput.ToolName
				if toolName != "" {
					fmt.Printf("  🔧 [%s → %s] %s\n", role, toolName, msg.Content)
				} else {
					fmt.Printf("  💬 [%s] %s\n", role, msg.Content)
				}
			}
		}
	}
	fmt.Println()

	// 7. ReAct 循环流程说明
	fmt.Println("【7】ReAct 循环流程说明")
	fmt.Println("  1️⃣  用户提问 → Agent 接收输入")
	fmt.Println("  2️⃣  Agent 思考 → 决定是否调用工具")
	fmt.Println("  3️⃣  工具执行 → 返回结果")
	fmt.Println("  4️⃣  Agent 观察 → 综合结果思考下一步")
	fmt.Println("  5️⃣  循环 2-4 直到 Agent 认为可以回答")
	fmt.Println("  6️⃣  Agent 输出最终回复")
	fmt.Println()

	fmt.Println("=== Day 15 完成！===")
	fmt.Println("验证标准: Agent 创建成功, ReAct 循环执行, 工具被调用")
	fmt.Println("当前状态: ✅ ReAct Agent 深入完成")

	_ = time.Now
	_ = schema.UserMessage
}
