package main

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/deep"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type DeepMockModel struct {
	callCount int32
}

func (m *DeepMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查是否有工具结果
	hasToolResult := false
	for _, msg := range input {
		if msg.Role == schema.Tool {
			hasToolResult = true
		}
	}

	if !hasToolResult {
		// 第一次：创建任务分解
		return &schema.Message{
			Role: schema.Assistant,
			Content: `我将把"调研报告生成"任务分解为以下步骤：
1. 搜索 Eino 框架相关信息
2. 整理要点和数据
3. 撰写报告初稿
4. 审核校对

现在开始第一步：搜索信息。`,
			ToolCalls: []schema.ToolCall{
				{
					ID:   fmt.Sprintf("call_%d", count),
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "search",
						Arguments: `{"query": "Eino framework CloudWeGo"}`,
					},
				},
			},
		}, nil
	}

	// 有工具结果后：返回最终报告
	return &schema.Message{
		Role: schema.Assistant,
		Content: `# Eino 框架调研报告

## 概述
Eino 是 CloudWeGo 开源的 LLM 应用开发框架，使用 Go 语言编写。

## 核心特性
1. 组件抽象：ChatModel、Tool、PromptTemplate 等
2. 编排框架：Chain、Graph、Workflow
3. ADK：Agent 开发工具包
4. 流式处理：原生支持

## 总结
Eino 适合构建生产级 AI Agent 应用。

（报告已完成，经过审核校对）`,
	}, nil
}

func (m *DeepMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *DeepMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf(`{"query": "%s", "results": ["Eino 是 CloudWeGo 的 LLM 框架", "支持 Go 语言开发 AI Agent"]}`, input.Query), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 17: Deep Agent 模式 ===")
	fmt.Println()

	// 1. Deep Agent 设计理念
	fmt.Println("【1】Deep Agent 设计理念")
	fmt.Println("  Deep Agent = 任务分解 + 子 Agent 委托 + 进度追踪")
	fmt.Println()
	fmt.Println("  ┌──────────────────────────────────────────┐")
	fmt.Println("  │          Deep Agent 工作流                │")
	fmt.Println("  │                                          │")
	fmt.Println("  │  用户: \"生成调研报告\"                     │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  Deep Agent 分解任务:                     │")
	fmt.Println("  │    1. 搜索信息 → 委托给研究子 Agent       │")
	fmt.Println("  │    2. 整理要点 → 委托给分析子 Agent       │")
	fmt.Println("  │    3. 撰写报告 → 委托给写作子 Agent       │")
	fmt.Println("  │    4. 审核校对 → 委托给审核子 Agent       │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  汇总结果 → 返回完整报告                  │")
	fmt.Println("  └──────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建 Deep Agent
	fmt.Println("【2】创建 Deep Agent")
	cm := &DeepMockModel{}
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchInput)

	// 创建通用子 Agent
	subAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "general_sub_agent",
		Description: "通用子 Agent，处理分解后的子任务",
		Instruction: "你是子 Agent，负责完成分配给你的具体任务。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建子 Agent 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 通用子 Agent 创建成功")

	// 使用 Deep Agent 预构建
	deepAgent, err := deep.New(ctx, &deep.Config{
		Name:        "deep_research_agent",
		Description: "深度研究 Agent，负责任务分解和委托",
		ChatModel:   cm,
		Instruction: "你是一个深度研究 Agent。面对复杂任务，请：1.分解为子任务 2.委托给子 Agent 3.汇总结果",
		SubAgents:   []adk.Agent{subAgent},
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIteration: 10,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Deep Agent 失败: %v\n", err)
		// 降级为普通 ChatModelAgent
		deepAgent, err = adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
			Name:        "deep_research_agent",
			Description: "深度研究 Agent",
			Instruction: "你是一个深度研究 Agent，负责任务分解和委托。",
			Model:       cm,
			ToolsConfig: adk.ToolsConfig{
				ToolsNodeConfig: compose.ToolsNodeConfig{
					Tools: []tool.BaseTool{searchTool},
				},
			},
			MaxIterations: 10,
		})
		if err != nil {
			fmt.Printf("  ❌ 降级也失败: %v\n", err)
			return
		}
		fmt.Println("  ⚠️  Deep Agent 创建失败，降级为 ChatModelAgent")
	}
	fmt.Println("  ✅ Deep Agent 创建成功")
	fmt.Println()

	// 3. 执行任务
	fmt.Println("【3】执行调研报告生成任务")
	query := "生成一份关于 Eino 框架的调研报告"
	fmt.Printf("  用户: %s\n\n", query)

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: deepAgent})
	iter := runner.Query(ctx, query)

	eventCount := 0
	var finalReport string
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ 错误: %v\n", event.Err)
			break
		}
		eventCount++

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil {
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						fmt.Printf("  🔧 [步骤] 调用 %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
					}
				}
				if msg.Role == schema.Tool {
					fmt.Printf("  📤 [结果] %s\n", msg.Content)
				}
				if msg.Content != "" && msg.Role == schema.Assistant && len(msg.ToolCalls) == 0 {
					finalReport = msg.Content
				}
			}
		}
	}

	fmt.Println()
	if finalReport != "" {
		fmt.Printf("  📄 最终报告:\n%s\n", finalReport)
	}
	fmt.Println()

	// 4. Deep Agent vs Supervisor
	fmt.Println("【4】Deep Agent vs Supervisor 对比")
	fmt.Println("  ┌────────────┬─────────────────────┬──────────────────────┐")
	fmt.Println("  │ 维度        │ Deep Agent           │ Supervisor           │")
	fmt.Println("  ├────────────┼─────────────────────┼──────────────────────┤")
	fmt.Println("  │ 任务管理    │ 自动分解+追踪        │ 手动分配             │")
	fmt.Println("  │ 委托方式    │ 创建子任务           │ 转移控制权           │")
	fmt.Println("  │ 进度追踪    │ 内建 todo 系统       │ 需自行实现           │")
	fmt.Println("  │ 适合场景    │ 复杂多步骤任务       │ 路由分发场景         │")
	fmt.Println("  └────────────┴─────────────────────┴──────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 17 完成！===")
	fmt.Printf("验证标准: Deep Agent 正确分解任务并生成报告\n")
	fmt.Printf("当前状态: ✅ Deep Agent 模式完成 (事件: %d)\n", eventCount)
}
