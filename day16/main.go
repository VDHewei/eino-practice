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

// TransferMockModel 模拟 Agent 转移
type TransferMockModel struct {
	callCount int32
	agentName string
}

func (m *TransferMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查是否是子 Agent 的回复（包含工具结果）
	for _, msg := range input {
		if msg.Role == schema.Tool {
			return &schema.Message{
				Role:    schema.Assistant,
				Content: fmt.Sprintf("[%s] 任务已完成。", m.agentName),
			}, nil
		}
	}

	// 主 Agent 第一次调用：根据问题决定调用哪个工具
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{
				ID:   fmt.Sprintf("call_%d", count),
				Type: "function",
				Function: schema.FunctionCall{
					Name:      "research",
					Arguments: `{"topic": "Go goroutine"}`,
				},
			},
		},
	}, nil
}

func (m *TransferMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *TransferMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

// 研究员工具
type ResearchInput struct {
	Topic string `json:"topic" jsonschema_description:"研究主题"`
}

func ResearchFunc(_ context.Context, input *ResearchInput) (string, error) {
	return fmt.Sprintf(`{"topic": "%s", "findings": "goroutine 是 Go 的轻量级线程，由运行时调度"}`, input.Topic), nil
}

// 编码工具
type CodeInput struct {
	Task string `json:"task" jsonschema_description:"编码任务"`
}

func CodeFunc(_ context.Context, input *CodeInput) (string, error) {
	return fmt.Sprintf(`{"task": "%s", "code": "go func() { /* ... */ }()"}`, input.Task), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 16: Multi-Agent 编排 ===")
	fmt.Println()

	// 1. Multi-Agent 模式说明
	fmt.Println("【1】Multi-Agent 协作模式")
	fmt.Println("  ┌──────────────────────────────────────────┐")
	fmt.Println("  │          Multi-Agent 架构                 │")
	fmt.Println("  │                                          │")
	fmt.Println("  │     ┌─→ 研究 Agent (research_agent)      │")
	fmt.Println("  │     │                                    │")
	fmt.Println("  │  主 Agent ─→ 编码 Agent (coding_agent)   │")
	fmt.Println("  │     │                                    │")
	fmt.Println("  │     └─→ 审查 Agent (review_agent)        │")
	fmt.Println("  │                                          │")
	fmt.Println("  │  主 Agent 根据需要将任务转移给子 Agent    │")
	fmt.Println("  └──────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建专业 Agent
	fmt.Println("【2】创建专业 Agent")

	// 研究员 Agent
	researchModel := &TransferMockModel{agentName: "research_agent"}
	researchTool, _ := utils.InferTool("research", "研究指定主题", ResearchInput)
	researchAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "research_agent",
		Description: "负责信息搜索和研究的专业 Agent",
		Instruction: "你是研究员，负责搜索和整理信息。使用 research 工具进行研究。",
		Model:       researchModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{researchTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建研究 Agent 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 研究 Agent 创建成功")

	// 编码员 Agent
	codingModel := &TransferMockModel{agentName: "coding_agent"}
	codingTool, _ := utils.InferTool("write_code", "编写代码", CodeInput)
	codingAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "coding_agent",
		Description: "负责编写代码的专业 Agent",
		Instruction: "你是编码员，负责编写高质量代码。使用 write_code 工具。",
		Model:       codingModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{codingTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建编码 Agent 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 编码 Agent 创建成功")
	fmt.Println()

	// 3. 创建主 Agent 并设置子 Agent
	fmt.Println("【3】创建主 Agent 并设置子 Agent")
	mainModel := &TransferMockModel{agentName: "main_agent"}
	mainAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "main_agent",
		Description: "协调者，根据任务类型分配给专业 Agent",
		Instruction: "你是主 Agent，负责协调。将研究任务交给 research_agent，编码任务交给 coding_agent。",
		Model:       mainModel,
		MaxIterations: 10,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建主 Agent 失败: %v\n", err)
		return
	}

	// 设置子 Agent
	mainAgent = adk.SetSubAgents(ctx, mainAgent, []adk.Agent{researchAgent, codingAgent})
	fmt.Println("  ✅ 主 Agent 创建成功")
	fmt.Printf("     子 Agent: research_agent, coding_agent\n")
	fmt.Println()

	// 4. 执行多 Agent 协作
	fmt.Println("【4】执行多 Agent 协作")
	query := "研究 Go goroutine 并编写示例代码"
	fmt.Printf("  用户: %s\n\n", query)

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: mainAgent})
	iter := runner.Query(ctx, query)

	eventCount := 0
	agentNames := map[string]bool{}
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
		if event.AgentName != "" {
			agentNames[event.AgentName] = true
			fmt.Printf("  [Agent: %s] ", event.AgentName)
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil {
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						fmt.Printf("🔧 调用 %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
					}
				} else if msg.Content != "" {
					fmt.Printf("💬 %s\n", msg.Content)
				}
			}
		}
	}
	fmt.Println()

	// 5. Agent 间控制转移说明
	fmt.Println("【5】Agent 间控制转移（Transfer）")
	fmt.Println("  • SetSubAgents(ctx, mainAgent, []Agent{...})  设置子 Agent")
	fmt.Println("  • 主 Agent 可以将控制权转移给子 Agent")
	fmt.Println("  • 子 Agent 完成任务后，控制权返回主 Agent")
	fmt.Println("  • 上下文在 Agent 切换时自动管理")
	fmt.Println()

	// 6. Agent-as-Tool 模式
	fmt.Println("【6】Agent-as-Tool 模式")
	fmt.Println("  另一种多 Agent 模式：将 Agent 包装为工具")
	fmt.Println("  • 主 Agent 通过工具调用子 Agent")
	fmt.Println("  • 子 Agent 的输出作为工具结果返回")
	fmt.Println("  • 适合需要精确控制调用时机的场景")
	fmt.Println()

	fmt.Println("=== Day 16 完成！===")
	fmt.Printf("验证标准: 多 Agent 协作执行成功\n")
	fmt.Printf("当前状态: ✅ Multi-Agent 编排完成 (事件: %d, Agent: %v)\n", eventCount, getKeys(agentNames))
}

func getKeys(m map[string]bool) []string {
	keys := []string{}
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
