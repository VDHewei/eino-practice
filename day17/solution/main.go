package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	results := map[string]string{
		"eino":  "Eino 是 CloudWeGo 推出的 Go AI Agent 框架，提供组件化、编排和 ADK 能力。",
		"agent": "AI Agent 是能够自主推理和行动的智能体，通过 ReAct 循环与工具交互。",
	}
	if result, ok := results[input.Query]; ok {
		return result, nil
	}
	return fmt.Sprintf("搜索结果: 关于'%s'的综合信息。", input.Query), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 17: Deep Agent 模式 ===")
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
	fmt.Println("  ✅ 工具: search")
	fmt.Println()

	// 3. 创建子 Agent
	fmt.Println("【3】创建子 Agent")
	researchSubAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "research_sub",
		Description: "负责搜索和整理信息的研究员",
		Instruction: "你是一个信息研究员。搜索信息并整理结果。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIterations: 3,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建子 Agent 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 子 Agent '%s' 创建成功\n", researchSubAgent.Name(ctx))
	fmt.Println()

	// 4. 使用 deep.New 创建 Deep Agent
	fmt.Println("【4】使用 deep.New 创建 Deep Agent")
	deepAgent, err := deep.New(ctx, &deep.Config{
		Name:        "deep_researcher",
		Description: "一个能分解复杂任务并委托子 Agent 的深度研究员",
		ChatModel:   cm,
		Instruction: "你是一个深度研究员。对于复杂问题，先分解为子任务，然后逐个完成。请用中文回复。",
		SubAgents:   []adk.Agent{researchSubAgent},
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIteration: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Deep Agent 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ Deep Agent '%s' 创建成功\n", deepAgent.Name(ctx))
	fmt.Println()

	// 5. 运行 Deep Agent
	fmt.Println("【5】运行 Deep Agent")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: deepAgent})

	query := "请调研 Eino 框架的核心特性，并撰写一份简短的调研报告"
	fmt.Printf("  用户: %s\n", query)

	iter := runner.Query(ctx, query)
	eventCount := 0
	for {
		event, ok := iter.Next()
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
				toolName := event.Output.MessageOutput.ToolName
				agentName := event.AgentName
				if toolName != "" {
					fmt.Printf("  🔧 [%s → %s] %s\n", agentName, toolName, msg.Content)
				} else {
					fmt.Printf("  💬 [%s] %s\n", agentName, msg.Content)
				}
			}
		}
		eventCount++
	}
	fmt.Printf("  共 %d 个事件\n", eventCount)
	fmt.Println()

	// 6. Deep Agent 内置能力说明
	fmt.Println("【6】Deep Agent 内置能力")
	fmt.Println("  • write_todos: 任务分解和进度追踪工具")
	fmt.Println("  • task: 子 Agent 委托工具（自动路由到合适的子 Agent）")
	fmt.Println("  • 内置 Prompt: 教导模型如何高效使用工具")
	fmt.Println("  • 自动上下文管理: 大输出自动保存")
	fmt.Println()

	// 7. Deep Agent vs Supervisor 对比
	fmt.Println("【7】Deep Agent vs Supervisor 对比")
	fmt.Println("  ┌──────────────┬──────────────────────────────┬──────────────────────────────┐")
	fmt.Println("  │ 特性          │ Deep Agent                    │ Supervisor                    │")
	fmt.Println("  ├──────────────┼──────────────────────────────┼──────────────────────────────┤")
	fmt.Println("  │ 任务分解      │ ✅ 内置 write_todos           │ ❌ 需手动实现                 │")
	fmt.Println("  │ 子 Agent 委托 │ ✅ 内置 task 工具             │ ✅ 通过 SetSubAgents          │")
	fmt.Println("  │ 进度追踪      │ ✅ 自动                       │ ❌ 需手动实现                 │")
	fmt.Println("  │ 协调方式      │ 自主分解+委托                 │ Supervisor 路由决策           │")
	fmt.Println("  │ 适用场景      │ 复杂多步骤任务                │ 需要统一协调的场景            │")
	fmt.Println("  └──────────────┴──────────────────────────────┴──────────────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 17 完成！===")
	fmt.Println("验证标准: Deep Agent 创建成功, 搜索工具被调用, 任务被分解")
	fmt.Println("当前状态: ✅ Deep Agent 模式完成")
}
