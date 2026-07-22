package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 共享工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf("搜索结果: 关于'%s'的详细信息和最新研究进展。", input.Query), nil
}

type CodeRunInput struct {
	Code string `json:"code" jsonschema_description:"要执行的Go代码片段"`
}

func CodeRunFunc(_ context.Context, input *CodeRunInput) (string, error) {
	return fmt.Sprintf("代码执行成功: %s (输出: OK)", input.Code), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 16: Multi-Agent 编排 ===")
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

	// 2. 创建共享工具
	fmt.Println("【2】创建共享工具")
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchFunc)
	codeTool, _ := utils.InferTool("run_code", "执行Go代码", CodeRunFunc)
	fmt.Printf("  ✅ 工具: search, run_code\n")
	fmt.Println()

	// 3. 创建研究 Agent
	fmt.Println("【3】创建研究 Agent")
	researchAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "researcher",
		Description: "负责搜索和整理信息的研究员",
		Instruction: "你是一个信息研究员。使用 search 工具搜索用户需要的信息，整理后返回结果。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIterations: 3,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建研究 Agent 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 研究 Agent '%s' 创建成功\n", researchAgent.Name(ctx))
	fmt.Println()

	// 4. 创建编码 Agent
	fmt.Println("【4】创建编码 Agent")
	codingAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "coder",
		Description: "负责编写和执行代码的编程专家",
		Instruction: "你是一个Go编程专家。使用 run_code 工具执行代码，帮助用户解决编程问题。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{codeTool},
			},
		},
		MaxIterations: 3,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建编码 Agent 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 编码 Agent '%s' 创建成功\n", codingAgent.Name(ctx))
	fmt.Println()

	// 5. 使用 SetSubAgents 创建主 Agent
	fmt.Println("【5】使用 SetSubAgents 创建主 Agent")
	mainAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:         "coordinator",
		Description:  "协调员，根据用户需求分配给专业 Agent",
		Instruction:  "你是一个协调员。用户提研究相关问题时转移到 researcher，编程相关问题时转移到 coder。请用中文回复。",
		Model:        cm,
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建主 Agent 失败: %v\n", err)
		return
	}

	mainAgentWithSubs, err := adk.SetSubAgents(ctx, mainAgent, []adk.Agent{researchAgent, codingAgent})
	if err != nil {
		fmt.Printf("  ❌ SetSubAgents 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 主 Agent '%s' 绑定 %d 个子 Agent\n", mainAgentWithSubs.Name(ctx), 2)
	fmt.Println()

	// 6. 运行多 Agent 系统
	fmt.Println("【6】运行多 Agent 系统")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: mainAgentWithSubs})

	queries := []string{
		"帮我搜索Go语言并发编程的信息",
		"帮我写一个Hello World程序并执行",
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
					fmt.Printf("    🔄 转移到: %s\n", event.Action.TransferToAgent.DestAgentName)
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

	// 7. Agent-as-Tool 模式
	fmt.Println("【7】Agent-as-Tool 模式")
	researchAsTool := adk.NewAgentTool(ctx, researchAgent)
	fmt.Printf("  ✅ 研究员已封装为工具 (工具名=Agent名): %s\n", researchAgent.Name(ctx))

	// 使用 Agent-as-Tool 的主 Agent
	coordinatorWithToolAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "tool_coordinator",
		Description: "使用 Agent 工具的协调员",
		Instruction: "你是一个协调员。如果用户需要研究信息，使用 researcher 工具（即研究员Agent）。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{researchAsTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建工具协调员失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 工具协调员 '%s' 创建成功\n", coordinatorWithToolAgent.Name(ctx))
	fmt.Println()

	// 8. 两种模式对比
	fmt.Println("【8】两种多 Agent 模式对比")
	fmt.Println("  ┌──────────────────┬──────────────────────────┬──────────────────────────┐")
	fmt.Println("  │ 模式              │ 特点                      │ 适用场景                  │")
	fmt.Println("  ├──────────────────┼──────────────────────────┼──────────────────────────┤")
	fmt.Println("  │ SetSubAgents      │ 控制转移，上下文自动管理   │ Agent 间需要对话转移      │")
	fmt.Println("  │ NewAgentTool      │ Agent 作为工具被调用       │ 需要在工具流程中调用 Agent│")
	fmt.Println("  └──────────────────┴──────────────────────────┴──────────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 16 完成！===")
	fmt.Println("验证标准: 子 Agent 创建成功, SetSubAgents 绑定成功, Agent-as-Tool 模式工作")
	fmt.Println("当前状态: ✅ Multi-Agent 编排完成")

	_ = schema.UserMessage
}
