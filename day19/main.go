package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("mock response for callback demo", nil), nil
}
func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(schema.AssistantMessage("mock", nil), nil) }()
	return sr, nil
}
func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error { return nil }

// CallLog 记录调用信息
type CallLog struct {
	Timestamp time.Time
	NodeName  string
	NodeType  string
	Phase     string // OnStart / OnEnd / OnError
	Duration  time.Duration
	Input     string
	Output    string
	Error     error
}

// LoggingCallbackHandler 自定义回调处理器
type LoggingCallbackHandler struct {
	mu      sync.Mutex
	logs    []CallLog
	startTimes map[string]time.Time
}

func NewLoggingCallbackHandler() *LoggingCallbackHandler {
	return &LoggingCallbackHandler{
		startTimes: make(map[string]time.Time),
	}
}

func (h *LoggingCallbackHandler) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := fmt.Sprintf("%s-%s", info.Name, info.Type)
	h.startTimes[key] = time.Now()

	log := CallLog{
		Timestamp: time.Now(),
		NodeName:  info.Name,
		NodeType:  info.Type,
		Phase:     "OnStart",
	}
	h.logs = append(h.logs, log)
	return ctx
}

func (h *LoggingCallbackHandler) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	h.mu.Lock()
	defer h.mu.Unlock()

	key := fmt.Sprintf("%s-%s", info.Name, info.Type)
	startTime, ok := h.startTimes[key]
	duration := time.Duration(0)
	if ok {
		duration = time.Since(startTime)
	}

	log := CallLog{
		Timestamp: time.Now(),
		NodeName:  info.Name,
		NodeType:  info.Type,
		Phase:     "OnEnd",
		Duration:  duration,
	}
	h.logs = append(h.logs, log)
	return ctx
}

func (h *LoggingCallbackHandler) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	h.mu.Lock()
	defer h.mu.Unlock()

	log := CallLog{
		Timestamp: time.Now(),
		NodeName:  info.Name,
		NodeType:  info.Type,
		Phase:     "OnError",
		Error:     err,
	}
	h.logs = append(h.logs, log)
	return ctx
}

func (h *LoggingCallbackHandler) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo, input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	return ctx
}

func (h *LoggingCallbackHandler) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo, output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {
	return ctx
}

func (h *LoggingCallbackHandler) Needed(_ context.Context, _ *callbacks.RunInfo, timing callbacks.CallbackTiming) bool {
	return true
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 19: Callback 与 Trace 可观测性 ===")
	fmt.Println()

	// 1. Callback 机制说明
	fmt.Println("【1】Callback 机制概览")
	fmt.Println("  Eino 的 Callback 在固定切面注入逻辑:")
	fmt.Println("  • OnStart    — 组件开始执行时")
	fmt.Println("  • OnEnd      — 组件执行完成时")
	fmt.Println("  • OnError    — 组件执行出错时")
	fmt.Println("  • OnStartWithStreamInput  — 流式输入开始")
	fmt.Println("  • OnEndWithStreamOutput   — 流式输出结束")
	fmt.Println()

	// 2. 创建自定义 Callback Handler
	fmt.Println("【2】创建自定义 Callback Handler")
	handler := NewLoggingCallbackHandler()

	// 注册全局 Handler
	callbacks.AppendGlobalHandlers(handler)
	fmt.Println("  ✅ LoggingCallbackHandler 已注册为全局 Handler")
	fmt.Println()

	// 3. 在 Chain 中使用（自动触发 Callback）
	fmt.Println("【3】在 Chain 中执行（自动触发 Callback）")
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是{role}。"),
		schema.UserMessage("{question}"),
	)
	cm := &MockChatModel{}

	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendChatTemplate(tmpl, compose.WithNodeName("prompt_node")).
		AppendChatModel(cm, compose.WithNodeName("model_node"))

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	// 执行（Callback 会被自动触发）
	out, err := r.Invoke(ctx, map[string]any{
		"role":     "助手",
		"question": "hello",
	})
	if err != nil {
		fmt.Printf("  ❌ 执行失败: %v\n", err)
		return
	}
	fmt.Printf("  输出: %s\n", out.Content)
	fmt.Println()

	// 4. 查看回调日志
	fmt.Println("【4】查看回调日志")
	fmt.Printf("  共记录 %d 条回调事件:\n", len(handler.logs))
	for i, log := range handler.logs {
		fmt.Printf("  [%d] %s | %s.%s | %s", i+1,
			log.Timestamp.Format("15:04:05.000"),
			log.NodeName, log.NodeType, log.Phase)
		if log.Duration > 0 {
			fmt.Printf(" | 耗时: %v", log.Duration)
		}
		if log.Error != nil {
			fmt.Printf(" | 错误: %v", log.Error)
		}
		fmt.Println()
	}
	fmt.Println()

	// 5. 使用 HandlerBuilder（另一种创建方式）
	fmt.Println("【5】使用 HandlerBuilder 创建 Handler")
	callCount := 0
	builderHandler := callbacks.NewHandlerBuilder().
		OnStart(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			callCount++
			fmt.Printf("  [Builder Handler] OnStart: %s (%s)\n", info.Name, info.Type)
			return ctx
		}).
		OnEnd(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			fmt.Printf("  [Builder Handler] OnEnd: %s (%s)\n", info.Name, info.Type)
			return ctx
		}).
		Build()

	callbacks.AppendGlobalHandlers(builderHandler)
	fmt.Println("  ✅ HandlerBuilder Handler 已注册")
	fmt.Println()

	// 6. 关键监控指标
	fmt.Println("【6】关键监控指标")
	metrics := []struct {
		name string
		desc string
	}{
		{"延迟", "每个组件的执行时间（Duration）"},
		{"Token 消耗", "LLM 调用的 TokenUsage（Prompt/Completion/Total）"},
		{"工具调用链", "哪些工具被调用、参数和结果"},
		{"错误率", "OnError 触发次数 / 总调用次数"},
		{"吞吐量", "单位时间内的请求数"},
	}
	for _, m := range metrics {
		fmt.Printf("  • %-12s — %s\n", m.name, m.desc)
	}
	fmt.Println()

	// 7. OpenTelemetry 集成
	fmt.Println("【7】与 OpenTelemetry 集成")
	fmt.Println("  Eino Callback 可桥接到 OpenTelemetry:")
	fmt.Println("  • 每个 OnStart 创建一个 Span")
	fmt.Println("  • 每个 OnEnd 结束 Span 并记录属性")
	fmt.Println("  • OnError 记录异常事件")
	fmt.Println("  • 通过 callbacks.AppendGlobalHandlers 注册")
	fmt.Println()

	fmt.Println("=== Day 19 完成！===")
	fmt.Printf("验证标准: Callback 日志正确记录调用链\n")
	fmt.Printf("当前状态: ✅ Callback 与 Trace 可观测性完成 (日志: %d 条)\n", len(handler.logs))
}
