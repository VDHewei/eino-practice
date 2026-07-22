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

// ADKMockModel 模拟 ADK Agent 的 ChatModel
// 第一次调用返回工具调用，第二次返回最终回复
type ADKMockModel struct {
	callCount int32
}

func (m *ADKMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查最后一条消息是否是工具结果
	for _, msg := range input {
		if msg.Role == schema.Tool {
			// 工具执行后，返回最终回复
			return &schema.Message{
				Role:    schema.Assistant,
				Content: "北京当前气温 25°C，晴天，适合户外活动。",
			}, nil
		}
	}

	// 第一次调用：返回工具调用
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: schema.FunctionCall{
					Name:      "get_weather",
					Arguments: `{"city": "北京"}`,
				},
			},
		},
	}, nil
}

func (m *ADKMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}

func (m *ADKMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

// 天气工具
type WeatherInput struct {
	City string `json:"city" jsonschema_description:"城市名称"`
}

func WeatherFunc(_ context.Context, input *WeatherInput) (string, error) {
	return fmt.Sprintf(`{"city": "%s", "temperature": "25°C", "condition": "晴"}`, input.City), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 14: ADK 初探 - Agent Development Kit ===")
	fmt.Println()

	// 1. ADK 架构说明
	fmt.Println("【1】ADK 在 Eino 架构中的位置")
	fmt.Println("  ┌─────────────────────────────────────────┐")
	fmt.Println("  │           DevOps 工具层                  │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │     ★ ADK 层 (Agent Development Kit)     │")
	fmt.Println("  │  ChatModelAgent / DeepAgent / Supervisor  │")
	fmt.Println("  │  Runner / Event / Interrupt-Resume        │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │           编排层 (Compose)               │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │           组件层 (Components)            │")
	fmt.Println("  └─────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建 ChatModelAgent
	fmt.Println("【2】创建 ChatModelAgent")
	cm := &ADKMockModel{}

	// 创建天气工具
	weatherTool, _ := utils.InferTool("get_weather", "获取城市天气信息", WeatherFunc)

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "weather_agent",
		Description: "一个天气查询助手",
		Instruction: "你是一个天气助手，可以帮助用户查询城市天气。请使用 get_weather 工具查询天气信息。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{weatherTool},
			},
		},
		MaxIterations: 10,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Agent 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ ChatModelAgent 创建成功")
	fmt.Printf("     名称: weather_agent\n")
	fmt.Printf("     描述: 天气查询助手\n")
	fmt.Printf("     工具: get_weather\n")
	fmt.Printf("     最大迭代: 10\n")
	fmt.Println()

	// 3. 创建 Runner
	fmt.Println("【3】创建 Runner")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		EnableStreaming: false,
	})
	fmt.Println("  ✅ Runner 创建成功")
	fmt.Println()

	// 4. 执行对话并遍历事件
	fmt.Println("【4】执行对话并遍历 Agent 事件")
	fmt.Println("  用户: 北京今天天气怎么样？")
	fmt.Println()

	query := "北京今天天气怎么样？"
	iter := runner.Query(ctx, query)

	eventCount := 0
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}

		eventCount++

		if event.Err != nil {
			fmt.Printf("  ❌ 事件错误: %v\n", event.Err)
			break
		}

		// 打印事件信息
		fmt.Printf("  ── 事件 %d ──\n", eventCount)
		if event.AgentName != "" {
			fmt.Printf("  Agent: %s\n", event.AgentName)
		}

		// 获取消息
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, err := event.Output.MessageOutput.GetMessage()
			if err == nil && msg != nil {
				if msg.Content != "" {
					fmt.Printf("  消息[%s]: %s\n", msg.Role, msg.Content)
				}
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						fmt.Printf("  工具调用: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
					}
				}
			}
		}

		if event.Action != nil {
			fmt.Printf("  动作: %s\n", event.Action.Type)
		}
		fmt.Println()
	}

	fmt.Printf("  总事件数: %d\n", eventCount)
	fmt.Println()

	// 5. ADK 核心概念
	fmt.Println("【5】ADK 核心概念")
	concepts := []struct {
		name string
		desc string
	}{
		{"ChatModelAgent", "基于 ChatModel 的 ReAct Agent，自动处理工具调用循环"},
		{"Runner", "Agent 运行器，管理执行生命周期和状态"},
		{"AgentEvent", "Agent 执行过程中产生的事件，包含消息、动作等"},
		{"Message", "adk.Message = *schema.Message，统一的消1息类型"},
		{"Interrupt/Resume", "中断和恢复机制，支持人机协作"},
		{"Session", "会话管理，跨 Agent 传递数据和状态"},
	}
	for _, c := range concepts {
		fmt.Printf("  • %-16s — %s\n", c.name, c.desc)
	}
	fmt.Println()

	// 6. Runner API
	fmt.Println("【6】Runner API")
	fmt.Println("  adk.NewRunner(ctx, RunnerConfig{Agent, EnableStreaming, CheckPointStore})")
	fmt.Println("  • runner.Query(ctx, query)    — 便捷方法，直接传字符串")
	fmt.Println("  • runner.Run(ctx, messages)   — 传入消息列表")
	fmt.Println("  • runner.Resume(ctx, id)      — 恢复中断的执行")
	fmt.Println("  返回 *AsyncIterator[*AgentEvent]")
	fmt.Println("  • iter.Next() → (*AgentEvent, bool)")
	fmt.Println()

	fmt.Println("=== Day 14 完成！===")
	fmt.Println("验证标准: Agent 正确调用工具并返回最终回复")
	fmt.Printf("当前状态: ✅ ADK 初探完成 (共 %d 个事件)\n", eventCount)
}
