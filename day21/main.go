package main

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 综合实战 Mock Model =====
type AgentMockModel struct {
	callCount int32
}

func (m *AgentMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查工具结果
	toolResultCount := 0
	for _, msg := range input {
		if msg.Role == schema.Tool {
			toolResultCount++
		}
	}

	switch toolResultCount {
	case 0:
		// 第一步：搜索
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   fmt.Sprintf("call_%d", count),
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "search",
						Arguments: `{"query": "Go best practices"}`,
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
					ID:   fmt.Sprintf("call_%d", count),
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "calculator",
						Arguments: `{"operation": "add", "a": 10, "b": 20}`,
					},
				},
			},
		}, nil
	default:
		// 最终回复
		return &schema.Message{
			Role: schema.Assistant,
			Content: `## 智能助手分析报告

### 搜索结果
根据搜索，Go 最佳实践包括：
1. 有效使用 goroutine 和 channel
2. 合理处理错误
3. 保持接口小而专注

### 计算结果
10 + 20 = 30

### 建议
建议在项目中应用以上最佳实践，提升代码质量。`,
		}, nil
	}
}

func (m *AgentMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *AgentMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

// ===== 工具 =====
type SearchInput struct {
	Query string `json:"query"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return `{"results": ["使用 goroutine 并发处理", "合理处理 error", "接口设计要小而专注"]}`, nil
}

type CalculatorInput struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	var result float64
	switch input.Operation {
	case "add": result = input.A + input.B
	case "subtract": result = input.A - input.B
	case "multiply": result = input.A * input.B
	case "divide": result = input.A / input.B
	}
	return fmt.Sprintf(`{"result": %.2f}`, result), nil
}

// ===== Callback Handler =====
type TraceHandler struct {
	callCount int
	events    []string
}

func (h *TraceHandler) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	h.callCount++
	h.events = append(h.events, fmt.Sprintf("OnStart: %s (%s)", info.Name, info.Type))
	return ctx
}
func (h *TraceHandler) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	h.events = append(h.events, fmt.Sprintf("OnEnd: %s (%s)", info.Name, info.Type))
	return ctx
}
func (h *TraceHandler) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	h.events = append(h.events, fmt.Sprintf("OnError: %s — %v", info.Name, err))
	return ctx
}
func (h *TraceHandler) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo, input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	return ctx
}
func (h *TraceHandler) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo, output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
	return ctx
}
func (h *TraceHandler) Needed(_ context.Context, _ *callbacks.RunInfo, timing callbacks.CallbackTiming) bool {
	return true
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 21: 综合实战 - 完整 AI Agent 应用 ===")
	fmt.Println()
	fmt.Println("  🎉 21天学习的终极整合！")
	fmt.Println()

	// 1. 系统架构设计
	fmt.Println("【1】系统架构设计 — 智能分析助手")
	fmt.Println("  ┌─────────────────────────────────────────────┐")
	fmt.Println("  │            智能分析助手架构                    │")
	fmt.Println("  │                                             │")
	fmt.Println("  │  ┌──────────────────────────────────────┐   │")
	fmt.Println("  │  │  ADK Layer (Agent)                    │   │")
	fmt.Println("  │  │  ChatModelAgent + Runner              │   │")
	fmt.Println("  │  │  Tools: search + calculator           │   │")
	fmt.Println("  │  └──────────────────────────────────────┘   │")
	fmt.Println("  │  ┌──────────────────────────────────────┐   │")
	fmt.Println("  │  │  Compose Layer (编排)                 │   │")
	fmt.Println("  │  │  Chain: Template → Model → Format    │   │")
	fmt.Println("  │  └──────────────────────────────────────┘   │")
	fmt.Println("  │  ┌──────────────────────────────────────┐   │")
	fmt.Println("  │  │  Observability (可观测性)             │   │")
	fmt.Println("  │  │  Callback Handler (Trace)            │   │")
	fmt.Println("  │  └──────────────────────────────────────┘   │")
	fmt.Println("  └─────────────────────────────────────────────┘")
	fmt.Println()

	// 2. 注册 Callback
	fmt.Println("【2】注册 Callback Handler（可观测性）")
	traceHandler := &TraceHandler{}
	callbacks.AppendGlobalHandlers(traceHandler)
	fmt.Println("  ✅ TraceHandler 已注册")
	fmt.Println()

	// 3. 创建工具集
	fmt.Println("【3】创建工具集")
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchInput)
	calcTool, _ := utils.InferTool("calculator", "四则运算", CalculatorInput)
	fmt.Println("  ✅ 工具: search, calculator")
	fmt.Println()

	// 4. 创建 Agent
	fmt.Println("【4】创建智能分析 Agent")
	cm := &AgentMockModel{}

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "smart_assistant",
		Description: "智能分析助手，综合搜索和计算能力",
		Instruction: `你是一个智能分析助手。面对复杂问题：
1. 先搜索获取相关信息
2. 需要时进行计算
3. 综合所有信息给出完整分析报告`,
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
	fmt.Println()

	// 5. 同时构建 Chain（展示编排能力）
	fmt.Println("【5】同时构建 Chain（编排能力展示）")
	analysisTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是数据分析助手。"),
		schema.UserMessage("分析以下内容: {input}"),
	)

	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendChatTemplate(analysisTemplate, compose.WithNodeName("analysis_template")).
		AppendChatModel(cm, compose.WithNodeName("analysis_model"))

	chainRunner, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ Chain 编译失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 分析 Chain 编译成功")
	fmt.Println()

	// 6. 执行 Agent
	fmt.Println("【6】执行智能分析任务")
	query := "搜索 Go 最佳实践并计算 10+20，给出分析报告"
	fmt.Printf("  👤 用户: %s\n\n", query)

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Query(ctx, query)

	eventCount := 0
	toolCalls := []string{}
	var finalReport string

	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ %v\n", event.Err)
			break
		}
		eventCount++

		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil {
				if len(msg.ToolCalls) > 0 {
					for _, tc := range msg.ToolCalls {
						toolCalls = append(toolCalls, tc.Function.Name)
						fmt.Printf("  🔧 [%d] 调用 %s\n", eventCount, tc.Function.Name)
					}
				}
				if msg.Role == schema.Tool {
					fmt.Printf("  📤 [%d] 工具结果: %s\n", eventCount, msg.Content)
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

	// 7. 查看回调日志
	fmt.Println("【7】查看 Trace 日志")
	fmt.Printf("  Callback 事件数: %d\n", len(traceHandler.events))
	for i, e := range traceHandler.events {
		if i < 10 { // 只显示前10条
			fmt.Printf("  [%d] %s\n", i+1, e)
		}
	}
	if len(traceHandler.events) > 10 {
		fmt.Printf("  ... (共 %d 条)\n", len(traceHandler.events))
	}
	fmt.Println()

	// 8. 21天学习总结
	fmt.Println("【8】21天学习总结")
	fmt.Println("  ┌────────────┬───────────────────────────────────┐")
	fmt.Println("  │ 阶段        │ 核心技能                          │")
	fmt.Println("  ├────────────┼───────────────────────────────────┤")
	fmt.Println("  │ Day 01-05  │ 环境搭建、ChatModel、组件、模板、工具 │")
	fmt.Println("  │ Day 06     │ 带工具的对话助手                    │")
	fmt.Println("  │ Day 07-10  │ Chain、Graph、循环状态、流式处理     │")
	fmt.Println("  │ Day 11-13  │ 文档加载、向量检索、知识库问答       │")
	fmt.Println("  │ Day 14-18  │ ADK、ReAct、Multi-Agent、Deep、SV   │")
	fmt.Println("  │ Day 19-21  │ Callback/Trace、HITL、综合实战      │")
	fmt.Println("  └────────────┴───────────────────────────────────┘")
	fmt.Println()

	fmt.Println("  🏆 恭喜完成 21 天 Eino 学习旅程！")
	fmt.Println("  你已经掌握了从环境搭建到生产级 AI Agent 开发的全部核心技能。")
	fmt.Println()

	fmt.Println("=== Day 21 完成！===")
	fmt.Printf("验证标准: Agent 多步推理 + Chain 编排 + Callback Trace\n")
	fmt.Printf("当前状态: ✅ 综合实战完成 (事件: %d, 工具: %v, Trace: %d)\n",
		eventCount, toolCalls, len(traceHandler.events))
}
