package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/prompt"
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
		"goroutine": "Goroutine 是 Go 语言中的轻量级线程，由 Go 运行时管理。",
		"eino":      "Eino 是 CloudWeGo 推出的 Go AI Agent 框架。",
		"channel":   "Channel 是 goroutine 间通信的管道。",
	}
	if result, ok := results[input.Query]; ok {
		return result, nil
	}
	return fmt.Sprintf("搜索结果: 关于'%s'的综合信息。", input.Query), nil
}

type CalculatorInput struct {
	A float64 `json:"a" jsonschema_description:"第一个操作数"`
	B float64 `json:"b" jsonschema_description:"第二个操作数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	return fmt.Sprintf(`{"result": %.2f}`, input.A+input.B), nil
}

// ===== 回调日志记录 =====

type TraceLog struct {
	Timing   string
	Name     string
	CompType string
	Duration time.Duration
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 21: 综合实战 - 完整 AI Agent 应用 ===")
	fmt.Println()

	// ===== 第一部分：Agent 构建 =====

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

	// 2. 创建工具集
	fmt.Println("【2】创建工具集")
	searchTool, _ := utils.InferTool("search", "搜索信息", SearchInput{}, SearchFunc)
	calcTool, _ := utils.InferTool("calculator", "执行加法计算", CalculatorInput{}, CalculatorFunc)
	tools := []tool.BaseTool{searchTool, calcTool}
	fmt.Printf("  ✅ 工具: search, calculator\n")
	fmt.Println()

	// 3. 创建自定义 Callback（可观测性）
	fmt.Println("【3】创建自定义 Callback（可观测性）")
	var traceLogs []TraceLog
	startTimes := make(map[string]time.Time)

	traceHandler := callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			startTimes[info.Name] = time.Now()
			fmt.Printf("  ▶ [Trace] Start: %s (%s)\n", info.Name, info.Type)
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			st, ok := startTimes[info.Name]
			var d time.Duration
			if ok {
				d = time.Since(st)
			}
			fmt.Printf("  ◀ [Trace] End: %s (%s) duration=%v\n", info.Name, info.Type, d)
			traceLogs = append(traceLogs, TraceLog{Timing: "End", Name: info.Name, CompType: info.Type, Duration: d})
			return ctx
		}).
		Build()
	fmt.Println("  ✅ 自定义 TraceCallback 创建成功")
	fmt.Println()

	// 4. 创建 ChatModelAgent
	fmt.Println("【4】创建 ChatModelAgent")
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "research_assistant",
		Description: "智能研究助手，可以搜索信息和做计算",
		Instruction: "你是一个智能研究助手。使用 search 工具搜索信息，使用 calculator 工具进行计算。综合工具结果给出完整回答。请用中文回复。",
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

	// 5. 运行 Agent（多步推理）
	fmt.Println("【5】运行 Agent（多步推理）")
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})

	query := "搜索 goroutine 的信息，然后计算 8 + 8 等于多少"
	fmt.Printf("  用户: %s\n", query)

	iter := runner.Query(ctx, query)
	stepCount := 0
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

	// ===== 第二部分：Chain 编排 =====

	// 6. 构建摘要 Chain
	fmt.Println("【6】构建摘要 Chain")
	summaryTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage("请将以下内容总结为一句话："),
		schema.UserMessage("{text}"),
	)

	summaryChain := compose.NewChain[map[string]any, string]()
	summaryChain.
		AppendChatTemplate(summaryTemplate, compose.WithNodeName("summary_prompt")).
		AppendChatModel(cm, compose.WithNodeName("summary_model")).
		AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (string, error) {
			return strings.TrimSpace(msg.Content), nil
		}), compose.WithNodeName("format"))

	summaryR, err := summaryChain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译摘要链失败: %v\n", err)
		return
	}

	longText := "Go 语言是一种静态类型、编译型的编程语言，由 Google 开发。它具有简洁的语法、高效的并发模型和快速的编译速度。"
	summaryOut, err := summaryR.Invoke(ctx, map[string]any{"text": longText}, compose.WithCallbacks(traceHandler))
	if err != nil {
		fmt.Printf("  ❌ 调用摘要链失败: %v\n", err)
		return
	}
	fmt.Printf("  输入: %s...\n", longText[:50])
	fmt.Printf("  摘要: %s\n", summaryOut)
	fmt.Println()

	// ===== 第三部分：统计与总结 =====

	// 7. Trace 统计
	fmt.Println("【7】Trace 统计")
	fmt.Printf("  共 %d 条 Trace 记录\n", len(traceLogs))
	for i, log := range traceLogs {
		fmt.Printf("  [%d] %s | %s | %s | %v\n", i+1, log.Timing, log.Name, log.CompType, log.Duration)
	}
	fmt.Println()

	// 8. 架构总结
	fmt.Println("【8】综合实战架构总结")
	fmt.Println("  ┌─────────────────────────────────────────────────┐")
	fmt.Println("  │              综合实战架构                         │")
	fmt.Println("  ├─────────────────────────────────────────────────┤")
	fmt.Println("  │  ADK 层:  ChatModelAgent + Runner               │")
	fmt.Println("  │           ├── 工具调用 (search, calculator)      │")
	fmt.Println("  │           └── ReAct 循环 (自主推理)              │")
	fmt.Println("  │  编排层:  Chain (Prompt → Model → Lambda)       │")
	fmt.Println("  │           └── 摘要链 (文本压缩)                  │")
	fmt.Println("  │  可观测性: Callback Handler                      │")
	fmt.Println("  │           ├── OnStart (开始追踪)                 │")
	fmt.Println("  │           └── OnEnd (耗时统计)                   │")
	fmt.Println("  └─────────────────────────────────────────────────┘")
	fmt.Println()

	// 9. 21 天学习路线总结
	fmt.Println("【9】21 天学习路线总结")
	fmt.Println("  Week 1 (Day 01-07): 基础组件 + Chain 编排")
	fmt.Println("  Week 2 (Day 08-14): Graph 编排 + RAG + ADK 入门")
	fmt.Println("  Week 3 (Day 15-21): Agent 高级 + 多 Agent + 可观测性 + 综合实战")
	fmt.Println()

	fmt.Println("=== Day 21 完成！===")
	fmt.Println("验证标准: Agent 运行成功, 工具被调用, Callback 记录事件, Chain 编译成功")
	fmt.Println("当前状态: ✅ 综合实战完成")
	fmt.Println()
	fmt.Println("🎉 恭喜完成 21 天 Eino 学习课程！")
}
