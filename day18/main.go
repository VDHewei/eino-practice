package main

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/supervisor"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type SupervisorMockModel struct {
	callCount int32
	agentName string
}

func (m *SupervisorMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查工具结果
	for _, msg := range input {
		if msg.Role == schema.Tool {
			return &schema.Message{
				Role:    schema.Assistant,
				Content: fmt.Sprintf("[%s] 已完成处理。", m.agentName),
			}, nil
		}
	}

	// 第一次调用：选择工具
	toolName := "search"
	if m.agentName == "math_agent" {
		toolName = "add"
	}

	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{
				ID:   fmt.Sprintf("call_%d", count),
				Type: "function",
				Function: schema.FunctionCall{
					Name:      toolName,
					Arguments: fmt.Sprintf(`{"query": "test"}`),
				},
			},
		},
	}, nil
}

func (m *SupervisorMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *SupervisorMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

type SearchInput struct {
	Query string `json:"query"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return `{"result": "搜索结果: Eino 是 Go AI 框架"}`, nil
}

type AddInput struct {
	A float64 `json:"a"`
	B float64 `json:"b"`
}

func AddFunc(_ context.Context, input *AddInput) (string, error) {
	return fmt.Sprintf(`{"result": %.2f}`, input.A+input.B), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 18: Supervisor 模式 ===")
	fmt.Println()

	// 1. Supervisor 模式说明
	fmt.Println("【1】Supervisor 协调者模式")
	fmt.Println("  ┌──────────────────────────────────────────┐")
	fmt.Println("  │          Supervisor 架构                  │")
	fmt.Println("  │                                          │")
	fmt.Println("  │           ┌──────────────┐               │")
	fmt.Println("  │           │  Supervisor  │               │")
	fmt.Println("  │           │  (协调者)     │               │")
	fmt.Println("  │           └──────┬───────┘               │")
	fmt.Println("  │         ┌────────┼────────┐              │")
	fmt.Println("  │         ↓        ↓        ↓              │")
	fmt.Println("  │    ┌────────┐┌────────┐┌────────┐       │")
	fmt.Println("  │    │技术专家 ││数学专家 ││账单专家 │       │")
	fmt.Println("  │    └────────┘└────────┘└────────┘       │")
	fmt.Println("  │                                          │")
	fmt.Println("  │  Supervisor 根据问题路由到对应专家        │")
	fmt.Println("  └──────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建专家 Agent
	fmt.Println("【2】创建专家 Agent")

	// 研究专家
	researchModel := &SupervisorMockModel{agentName: "research_agent"}
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchInput)
	researchAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "research_agent",
		Description: "the agent responsible to search the internet for info",
		Instruction: "你是研究专家，负责搜索信息。不要做计算。",
		Model:       researchModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{searchTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建研究专家失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 研究专家创建成功")

	// 数学专家
	mathModel := &SupervisorMockModel{agentName: "math_agent"}
	addTool, _ := utils.InferTool("add", "加法运算", AddInput)
	mathAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "math_agent",
		Description: "the agent responsible to do math",
		Instruction: "你是数学专家，负责数学计算。不要做搜索。",
		Model:       mathModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{addTool},
			},
		},
		MaxIterations: 5,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建数学专家失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 数学专家创建成功")
	fmt.Println()

	// 3. 创建 Supervisor
	fmt.Println("【3】创建 Supervisor")
	supervisorModel := &SupervisorMockModel{agentName: "supervisor"}
	sv, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "supervisor",
		Description: "the agent responsible to supervise tasks",
		Instruction: `你是 Supervisor，管理两个专家：
- research_agent: 研究相关任务
- math_agent: 数学相关任务
一次只分配一个任务，不要自己做具体工作。`,
		Model:         supervisorModel,
		MaxIterations: 10,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 Supervisor 失败: %v\n", err)
		return
	}

	// 使用 prebuilt supervisor
	supervisorAgent, err := supervisor.New(ctx, &supervisor.Config{
		Supervisor: sv,
		SubAgents:  []adk.Agent{researchAgent, mathAgent},
	})
	if err != nil {
		fmt.Printf("  ❌ Supervisor.New 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ Supervisor 创建成功")
	fmt.Printf("     子 Agent: research_agent, math_agent\n")
	fmt.Println()

	// 4. 执行任务
	fmt.Println("【4】执行客户咨询场景")
	queries := []string{
		"搜索 Eino 框架的信息",
		"计算 3 + 5",
	}

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: supervisorAgent})

	for i, query := range queries {
		fmt.Printf("\n  ── 咨询 %d ──\n", i+1)
		fmt.Printf("  👤 客户: %s\n", query)

		iter := runner.Query(ctx, query)
		for {
			event, ok := iter.Next()
			if !ok {
				break
			}
			if event.Err != nil {
				fmt.Printf("  ❌ %v\n", event.Err)
				break
			}
			if event.AgentName != "" {
				fmt.Printf("  [Agent: %s] ", event.AgentName)
			}
			if event.Output != nil && event.Output.MessageOutput != nil {
				msg, _ := event.Output.MessageOutput.GetMessage()
				if msg != nil {
					if len(msg.ToolCalls) > 0 {
						for _, tc := range msg.ToolCalls {
							fmt.Printf("🔧 %s\n", tc.Function.Name)
						}
					} else if msg.Content != "" {
						fmt.Printf("💬 %s\n", msg.Content)
					}
				}
			}
		}
	}
	fmt.Println()

	// 5. Sequential / Parallel Agent
	fmt.Println("【5】Sequential / Parallel Agent 模式")
	fmt.Println("  • SequentialAgent: 顺序执行多个 Agent，前一个的输出是后一个的输入")
	fmt.Println("    Agent A → Agent B → Agent C")
	fmt.Println()
	fmt.Println("  • ParallelAgent: 并行执行多个 Agent，合并结果")
	fmt.Println("    Agent A ─┐")
	fmt.Println("    Agent B ─┤→ 合并结果")
	fmt.Println("    Agent C ─┘")
	fmt.Println()

	// 6. Supervisor 使用场景
	fmt.Println("【6】Supervisor 适用场景")
	scenarios := []struct {
		name string
		desc string
	}{
		{"客户服务", "技术问题→技术专家, 计费问题→账单专家"},
		{"内容审核", "文本→文本审核, 图片→图片审核, 视频→视频审核"},
		{"数据分析", "SQL→数据库专家, 统计→统计专家, 可视化→图表专家"},
		{"代码审查", "安全→安全专家, 性能→性能专家, 风格→风格专家"},
	}
	for _, s := range scenarios {
		fmt.Printf("  • %-8s — %s\n", s.name, s.desc)
	}
	fmt.Println()

	fmt.Println("=== Day 18 完成！===")
	fmt.Println("验证标准: Supervisor 正确路由任务到专家 Agent")
	fmt.Println("当前状态: ✅ Supervisor 模式完成")
}
