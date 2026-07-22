package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/prompt"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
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
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建工具集
	fmt.Println("【2】创建工具集")
	// TODO: 使用 utils.InferTool 创建 search 和 calculator 工具
	fmt.Println("  ⚠️  请完成 TODO: 创建工具集")
	fmt.Println()

	// 3. 创建自定义 Callback
	fmt.Println("【3】创建自定义 Callback（可观测性）")
	// TODO: 使用 callbacks.NewHandlerBuilder() 构建追踪 Handler
	fmt.Println("  ⚠️  请完成 TODO: 创建自定义 Callback")
	fmt.Println()

	// 4. 创建 ChatModelAgent
	fmt.Println("【4】创建 ChatModelAgent")
	// TODO: 创建智能研究助手 Agent
	// 提示:
	//   agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "research_assistant", Description: "智能研究助手",
	//       Instruction: "搜索信息并做计算。", Model: cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: tools},
	//       },
	//       MaxIterations: 5,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModelAgent")
	fmt.Println()

	// 5. 运行 Agent
	fmt.Println("【5】运行 Agent（多步推理）")
	// TODO: 创建 Runner 并运行
	fmt.Println("  ⚠️  请完成 TODO: 运行 Agent")
	fmt.Println()

	// ===== 第二部分：Chain 编排 =====

	// 6. 构建摘要 Chain
	fmt.Println("【6】构建摘要 Chain")
	// TODO: 使用 Chain 构建 PromptTemplate → ChatModel 的摘要链
	// 提示:
	//   summaryTemplate := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("请将以下内容总结为一句话："),
	//       schema.UserMessage("{text}"),
	//   )
	//   summaryChain := compose.NewChain[map[string]any, string]()
	//   summaryChain.
	//       AppendChatTemplate(summaryTemplate, compose.WithNodeName("summary_prompt")).
	//       AppendChatModel(cm, compose.WithNodeName("summary_model")).
	//       AppendLambda(compose.InvokableLambda(func(ctx context.Context, msg *schema.Message) (string, error) {
	//           return strings.TrimSpace(msg.Content), nil
	//       }), compose.WithNodeName("format"))
	//   summaryR, _ := summaryChain.Compile(ctx)
	//   summaryOut, _ := summaryR.Invoke(ctx, map[string]any{"text": "..."}, compose.WithCallbacks(traceHandler))
	fmt.Println("  ⚠️  请完成 TODO: 构建摘要 Chain")
	fmt.Println()

	// ===== 第三部分：总结 =====

	// 7. 架构总结
	fmt.Println("【7】综合实战架构总结")
	fmt.Println("  ADK 层:  ChatModelAgent + Runner + 工具调用 + ReAct 循环")
	fmt.Println("  编排层:  Chain (Prompt → Model → Lambda) 摘要链")
	fmt.Println("  可观测性: Callback Handler (OnStart/OnEnd 追踪)")
	fmt.Println()

	// 8. 21 天学习路线总结
	fmt.Println("【8】21 天学习路线总结")
	fmt.Println("  Week 1 (Day 01-07): 基础组件 + Chain 编排")
	fmt.Println("  Week 2 (Day 08-14): Graph 编排 + RAG + ADK 入门")
	fmt.Println("  Week 3 (Day 15-21): Agent 高级 + 多 Agent + 可观测性 + 综合实战")
	fmt.Println()

	fmt.Println("=== Day 21 完成！===")
	fmt.Println("验证标准: Agent 运行成功, 工具被调用, Callback 记录事件, Chain 编译成功")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")
	fmt.Println()
	fmt.Println("🎉 恭喜完成 21 天 Eino 学习课程！")

	_ = ctx
	_ = llm.DefaultConfig
	_ = time.Now
	_ = strings.TrimSpace
	_ = prompt.FromMessages
	_ = schema.FString
	_ = compose.WithNodeName
	_ = compose.WithCallbacks
	_ = callbacks.NewHandlerBuilder
}
