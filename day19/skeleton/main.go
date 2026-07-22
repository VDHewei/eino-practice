package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 用于记录回调事件的结构体 =====

type LogEntry struct {
	Timestamp time.Time
	Timing    string
	Name      string
	CompType  string
	Duration  time.Duration
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 19: Callback 与 Trace 可观测性 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建自定义 CallbackHandler
	fmt.Println("【2】创建自定义 CallbackHandler")
	// TODO: 使用 callbacks.NewHandlerBuilder() 构建自定义 Handler
	// 提示:
	//   var logs []LogEntry
	//   startTimes := make(map[string]time.Time)
	//   handler := callbacks.NewHandlerBuilder().
	//       OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	//           key := info.Name + "-" + info.Type
	//           startTimes[key] = time.Now()
	//           fmt.Printf("  ▶ OnStart: name=%s, type=%s\n", info.Name, info.Type)
	//           logs = append(logs, LogEntry{Timestamp: time.Now(), Timing: "OnStart", Name: info.Name, CompType: info.Type})
	//           return ctx
	//       }).
	//       OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	//           key := info.Name + "-" + info.Type
	//           duration := time.Since(startTimes[key])
	//           fmt.Printf("  ◀ OnEnd: name=%s, type=%s, duration=%v\n", info.Name, info.Type, duration)
	//           logs = append(logs, LogEntry{Timestamp: time.Now(), Timing: "OnEnd", Name: info.Name, CompType: info.Type, Duration: duration})
	//           return ctx
	//       }).
	//       OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	//           fmt.Printf("  ❌ OnError: name=%s, type=%s, err=%v\n", info.Name, info.Type, err)
	//           return ctx
	//       }).
	//       Build()
	fmt.Println("  ⚠️  请完成 TODO: 创建自定义 CallbackHandler")
	fmt.Println()

	// 3. 构建 Chain 并注入 Callback
	fmt.Println("【3】构建 Chain 并注入 Callback")
	// TODO: 构建 PromptTemplate → ChatModel 的 Chain，并在调用时注入 Callback
	// 提示:
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("你是一个{role}。"),
	//       schema.UserMessage("{question}"),
	//   )
	//   chain := compose.NewChain[map[string]any, *schema.Message]()
	//   chain.
	//       AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
	//       AppendChatModel(cm, compose.WithNodeName("chatmodel"))
	//   r, err := chain.Compile(ctx)
	//   out, err := r.Invoke(ctx, map[string]any{
	//       "role": "Go 专家", "question": "什么是goroutine？",
	//   }, compose.WithCallbacks(handler))
	fmt.Println("  ⚠️  请完成 TODO: 构建 Chain 并注入 Callback")
	fmt.Println()

	// 4. 回调时机说明
	fmt.Println("【4】回调时机说明")
	fmt.Println("  Eino 提供五个回调时机：")
	fmt.Println("  • OnStart: 组件开始执行时")
	fmt.Println("  • OnEnd: 组件正常完成时")
	fmt.Println("  • OnError: 组件执行出错时")
	fmt.Println("  • OnStartWithStreamInput: 流式输入开始时")
	fmt.Println("  • OnEndWithStreamOutput: 流式输出结束时")
	fmt.Println()

	// 5. 生产环境可观测性建议
	fmt.Println("【5】生产环境可观测性建议")
	fmt.Println("  • 记录每次 LLM 调用的延迟和 Token 用量")
	fmt.Println("  • 追踪工具调用链，定位性能瓶颈")
	fmt.Println("  • 集成 OpenTelemetry 实现分布式追踪")
	fmt.Println("  • 设置告警：延迟超阈值、错误率过高")
	fmt.Println()

	fmt.Println("=== Day 19 完成！===")
	fmt.Println("验证标准: CallbackHandler 创建成功, OnStart/OnEnd 事件被记录")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = schema.FString
	_ = compose.WithNodeName
	_ = compose.WithCallbacks
	_ = callbacks.NewHandlerBuilder
	_ = strings.TrimSpace
	_ = time.Now
}
