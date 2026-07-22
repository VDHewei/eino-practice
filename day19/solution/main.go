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
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建失败: %v\n", err)
		return
	}
	cfg := llm.DefaultConfig()
	llm.PrintConfig(cfg)
	fmt.Println()

	// 2. 创建自定义 CallbackHandler
	fmt.Println("【2】创建自定义 CallbackHandler")
	var logs []LogEntry
	startTimes := make(map[string]time.Time)

	handler := callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			key := info.Name + "-" + info.Type
			startTimes[key] = time.Now()
			fmt.Printf("  ▶ OnStart: name=%s, type=%s\n", info.Name, info.Type)
			logs = append(logs, LogEntry{Timestamp: time.Now(), Timing: "OnStart", Name: info.Name, CompType: info.Type})
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			key := info.Name + "-" + info.Type
			startTime, ok := startTimes[key]
			var duration time.Duration
			if ok {
				duration = time.Since(startTime)
			}
			fmt.Printf("  ◀ OnEnd: name=%s, type=%s, duration=%v\n", info.Name, info.Type, duration)
			logs = append(logs, LogEntry{Timestamp: time.Now(), Timing: "OnEnd", Name: info.Name, CompType: info.Type, Duration: duration})
			return ctx
		}).
		OnErrorFn(func(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
			fmt.Printf("  ❌ OnError: name=%s, type=%s, err=%v\n", info.Name, info.Type, err)
			logs = append(logs, LogEntry{Timestamp: time.Now(), Timing: "OnError", Name: info.Name, CompType: info.Type})
			return ctx
		}).
		Build()
	fmt.Println("  ✅ 自定义 CallbackHandler 创建成功")
	fmt.Println()

	// 3. 构建 Chain 并注入 Callback
	fmt.Println("【3】构建 Chain 并注入 Callback")
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个{role}。"),
		schema.UserMessage("{question}"),
	)

	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendChatTemplate(tmpl, compose.WithNodeName("prompt")).
		AppendChatModel(cm, compose.WithNodeName("chatmodel"))

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	fmt.Println("  调用 Chain（带 Callback）：")
	out, err := r.Invoke(ctx, map[string]any{
		"role":     "Go 专家",
		"question": "什么是goroutine？",
	}, compose.WithCallbacks(handler))
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  输出: %s\n", strings.TrimSpace(out.Content))
	fmt.Println()

	// 4. 统计回调日志
	fmt.Println("【4】回调日志统计")
	fmt.Printf("  共 %d 条回调记录\n", len(logs))
	for i, log := range logs {
		if log.Duration > 0 {
			fmt.Printf("  [%d] %s | %s | %s | %v\n", i+1, log.Timing, log.Name, log.CompType, log.Duration)
		} else {
			fmt.Printf("  [%d] %s | %s | %s\n", i+1, log.Timing, log.Name, log.CompType)
		}
	}
	fmt.Println()

	// 5. 回调时机说明
	fmt.Println("【5】回调时机说明")
	fmt.Println("  Eino 提供五个回调时机：")
	fmt.Println("  • OnStart: 组件开始执行时")
	fmt.Println("  • OnEnd: 组件正常完成时")
	fmt.Println("  • OnError: 组件执行出错时")
	fmt.Println("  • OnStartWithStreamInput: 流式输入开始时")
	fmt.Println("  • OnEndWithStreamOutput: 流式输出结束时")
	fmt.Println()

	// 6. RunInfo 字段说明
	fmt.Println("【6】RunInfo 字段说明")
	fmt.Println("  RunInfo 包含当前执行组件的元信息：")
	fmt.Println("  • Name: 节点名称（如 'prompt', 'chatmodel'）")
	fmt.Println("  • Type: 组件类型（如 'ChatModel', 'ChatTemplate'）")
	fmt.Println("  这些信息帮助定位回调事件的来源")
	fmt.Println()

	// 7. 生产环境可观测性建议
	fmt.Println("【7】生产环境可观测性建议")
	fmt.Println("  • 记录每次 LLM 调用的延迟和 Token 用量")
	fmt.Println("  • 追踪工具调用链，定位性能瓶颈")
	fmt.Println("  • 集成 OpenTelemetry 实现分布式追踪")
	fmt.Println("  • 设置告警：延迟超阈值、错误率过高")
	fmt.Println()

	fmt.Println("=== Day 19 完成！===")
	fmt.Println("验证标准: CallbackHandler 创建成功, OnStart/OnEnd 事件被记录")
	fmt.Println("当前状态: ✅ Callback 与 Trace 可观测性完成")
}
