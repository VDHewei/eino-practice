package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/supervisor"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf("搜索结果: 关于'%s'的详细信息。", input.Query), nil
}

type CalculatorInput struct {
	A float64 `json:"a" jsonschema_description:"第一个操作数"`
	B float64 `json:"b" jsonschema_description:"第二个操作数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	return fmt.Sprintf(`{"result": %.2f}`, input.A+input.B), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 18: Supervisor 模式 ===")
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
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchFunc)
	calcTool, _ := utils.InferTool("calculator", "执行加法计算", CalculatorFunc)
	fmt.Println("  ✅ 工具: search, calculator")
	fmt.Println()

	// 3. 创建研究专家 Agent
	fmt.Println("【3】创建研究专家 Agent")
	researchExpert, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "research_expert",
		Description: "研究专家，负责搜索和整理信息",
		Instruction: "你是一个信息研究专家。使用 search 工具搜索信息。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIterations: 3,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建研究专家失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 研究专家 '%s' 创建成功\n", researchExpert.Name(ctx))
	fmt.Println()

	// 4. 创建数学专家 Agent
	fmt.Println("【4】创建数学专家 Agent")
	mathExpert, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "math_expert",
		Description: "数学专家，负责数学计算",
		Instruction: "你是一个数学专家。使用 calculator 工具进行计算。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{calcTool},
			},
		},
		MaxIterations: 3,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建数学专家失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 数学专家 '%s' 创建成功\n", mathExpert.Name(ctx))
	fmt.Println()

	// 5. 创建 Supervisor（协调者 Agent）
	fmt.Println("【5】创建 Supervisor（协调者 Agent）")
	supervisorAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:         "supervisor",
		Description:  "协调者，将问题路由到合适的专家",
		Instruction:  "你是一个协调者。研究相关问题转移到 research_expert，数学计算问题转移到 math_expert。请用中文回复。",
		Model:        cm,
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Supervisor 失败: %v\n", err)
		return
	}

	supervisorSystem, err := supervisor.New(ctx, &supervisor.Config{
		Supervisor: supervisorAgent,
		SubAgents:  []adk.Agent{researchExpert, mathExpert},
	})
	if err != nil {
		fmt.Printf("  ❌ 组装 Supervisor 系统失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ Supervisor 系统 '%s' 组装成功\n", supervisorSystem.Name(ctx))
	fmt.Println()

	// 6. 运行 Supervisor 系统
	fmt.Println("【6】运行 Supervisor 系统")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: supervisorSystem})

	queries := []string{
		"搜索Go语言的goroutine信息",
		"帮我计算 42 + 58",
	}

	for i, query := range queries {
		fmt.Printf("\n  --- 对话 %d ---\n", i+1)
		fmt.Printf("  用户: %s\n", query)

		iter := runner.Query(ctx, query)
		eventCount := 0
		for {
			event, ok := iter.Next()
			if !ok {
				break
			}
			if event.Err != nil {
				fmt.Printf("    ❌ 错误: %v\n", event.Err)
				continue
			}
			if event.Action != nil {
				if event.Action.TransferToAgent != nil {
					fmt.Printf("    🔄 路由到: %s\n", event.Action.TransferToAgent.DestAgentName)
				}
				if event.Action.Exit {
					fmt.Println("    ✅ Agent 正常退出")
				}
			}
			if event.Output != nil && event.Output.MessageOutput != nil {
				msg, _ := event.Output.MessageOutput.GetMessage()
				if msg != nil && msg.Content != "" {
					agentName := event.AgentName
					toolName := event.Output.MessageOutput.ToolName
					if toolName != "" {
						fmt.Printf("    🔧 [%s → %s] %s\n", agentName, toolName, msg.Content)
					} else {
						fmt.Printf("    💬 [%s] %s\n", agentName, msg.Content)
					}
				}
			}
			eventCount++
		}
		fmt.Printf("    共 %d 个事件\n", eventCount)
	}
	fmt.Println()

	// 7. Supervisor 模式说明
	fmt.Println("【7】Supervisor 模式说明")
	fmt.Println("  • Supervisor 是协调者，负责路由决策")
	fmt.Println("  • 子 Agent 只能与 Supervisor 通信（不能直接互聊）")
	fmt.Println("  • 子 Agent 完成任务后自动返回 Supervisor")
	fmt.Println("  • 适合需要统一协调和决策的场景")
	fmt.Println()

	// 8. Sequential / Parallel Agent 说明
	fmt.Println("【8】Sequential / Parallel Agent 说明")
	fmt.Println("  • SequentialAgent: 子 Agent 依次顺序执行")
	fmt.Println("    seq, _ := adk.NewSequentialAgent(ctx, &adk.SequentialAgentConfig{...})")
	fmt.Println("  • ParallelAgent: 子 Agent 并行执行，结果合并")
	fmt.Println("    para, _ := adk.NewParallelAgent(ctx, &adk.ParallelAgentConfig{...})")
	fmt.Println("  • 适合不需要 LLM 决策的确定性流程")
	fmt.Println()

	fmt.Println("=== Day 18 完成！===")
	fmt.Println("验证标准: 专家 Agent 创建成功, Supervisor 组装成功, 路由正确")
	fmt.Println("当前状态: ✅ Supervisor 模式完成")
}
