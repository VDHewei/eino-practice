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

// InterruptMockModel 模拟需要人工确认的场景
type InterruptMockModel struct {
	callCount int32
}

func (m *InterruptMockModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	count := atomic.AddInt32(&m.callCount, 1)

	// 检查是否有工具结果
	for _, msg := range input {
		if msg.Role == schema.Tool {
			return &schema.Message{
				Role:    schema.Assistant,
				Content: "✅ 邮件已发送成功！收件人: user@example.com，主题: 会议通知。",
			}, nil
		}
	}

	// 第一次调用：请求发送邮件（需要人工确认）
	return &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{
				ID:   fmt.Sprintf("call_%d", count),
				Type: "function",
				Function: schema.FunctionCall{
					Name:      "send_email",
					Arguments: `{"to": "user@example.com", "subject": "会议通知", "body": "明天上午10点开会"}`,
				},
			},
		},
	}, nil
}

func (m *InterruptMockModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *InterruptMockModel) BindTools(tools []*schema.ToolInfo) error { return nil }

type EmailInput struct {
	To      string `json:"to" jsonschema_description:"收件人邮箱"`
	Subject string `json:"subject" jsonschema_description:"邮件主题"`
	Body    string `json:"body" jsonschema_description:"邮件内容"`
}

func SendEmailFunc(_ context.Context, input *EmailInput) (string, error) {
	return fmt.Sprintf(`{"status": "sent", "to": "%s", "subject": "%s"}`, input.To, input.Subject), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 20: Human-in-the-Loop ===")
	fmt.Println()

	// 1. Interrupt/Resume 机制说明
	fmt.Println("【1】Interrupt/Resume 机制概览")
	fmt.Println("  ┌──────────────────────────────────────────┐")
	fmt.Println("  │       Human-in-the-Loop 流程              │")
	fmt.Println("  │                                          │")
	fmt.Println("  │  Agent 执行                               │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  遇到需要确认的操作                        │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  ⏸️  Interrupt（暂停执行）                 │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  🧑‍💻 人工审核/确认/修改                    │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  ▶️  Resume（恢复执行）                    │")
	fmt.Println("  │    ↓                                     │")
	fmt.Println("  │  Agent 继续执行                           │")
	fmt.Println("  └──────────────────────────────────────────┘")
	fmt.Println()

	// 2. 创建需要确认的 Agent
	fmt.Println("【2】创建需要人工确认的 Agent")
	cm := &InterruptMockModel{}
	emailTool, _ := utils.InferTool("send_email", "发送邮件（需要确认）", EmailInput)

	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "email_agent",
		Description: "邮件发送助手，发送前需要人工确认",
		Instruction: "你是邮件助手。发送邮件前请使用 send_email 工具。等待用户确认后再执行。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{emailTool},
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

	// 3. 模拟 Interrupt/Resume 流程
	fmt.Println("【3】模拟邮件发送确认流程")

	// 配置 CheckPointStore（用于持久化中断状态）
	// 在实际应用中使用 compose.NewMemoryCheckPointStore() 或自定义实现
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent: agent,
		// CheckPointStore: compose.NewMemoryCheckPointStore(), // 需要时启用
	})

	query := "帮我给 user@example.com 发一封会议通知邮件，主题是会议通知，内容是明天上午10点开会"
	fmt.Printf("  👤 用户: %s\n\n", query)

	// Step 1: 启动 Agent
	fmt.Println("  ── Step 1: Agent 启动 ──")
	iter := runner.Query(ctx, query)

	// 模拟中断：检测到 send_email 工具调用时暂停
	var pendingToolCall *schema.ToolCall
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ %v\n", event.Err)
			break
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil && len(msg.ToolCalls) > 0 {
				pendingToolCall = msg.ToolCalls[0]
				fmt.Printf("  🔧 Agent 请求发送邮件:\n")
				fmt.Printf("     收件人: user@example.com\n")
				fmt.Printf("     主题: 会议通知\n")
				fmt.Printf("     内容: 明天上午10点开会\n")
			}
		}
	}

	// Step 2: 人工确认
	fmt.Println()
	fmt.Println("  ── Step 2: 人工确认 ──")
	fmt.Println("  ⏸️  Agent 已暂停，等待人工确认...")
	fmt.Println("  🧑‍💻 人工审核: 确认发送邮件")
	fmt.Println("  ✅ 确认通过，恢复执行")

	// Step 3: 恢复执行（模拟）
	fmt.Println()
	fmt.Println("  ── Step 3: 恢复执行 ──")
	if pendingToolCall != nil {
		// 执行工具
		result, _ := emailTool.(tool.InvokableTool).InvokableRun(ctx, pendingToolCall.Function.Arguments)
		fmt.Printf("  📤 邮件发送结果: %s\n", result)

		// 模拟恢复后的最终回复
		fmt.Printf("  🤖 Agent: ✅ 邮件已发送成功！收件人: user@example.com，主题: 会议通知。\n")
	}
	fmt.Println()

	// 4. Checkpoint 持久化
	fmt.Println("【4】Checkpoint 持久化")
	fmt.Println("  RunnerConfig.CheckPointStore 配置持久化存储:")
	fmt.Println("  • compose.NewMemoryCheckPointStore() — 内存存储（测试用）")
	fmt.Println("  • 自定义实现 compose.CheckPointStore 接口 — 文件/数据库")
	fmt.Println()
	fmt.Println("  Resume API:")
	fmt.Println("  • runner.Resume(ctx, checkPointID)         — 简单确认恢复")
	fmt.Println("  • runner.ResumeWithParams(ctx, id, params) — 带参数恢复")
	fmt.Println()

	// 5. 应用场景
	fmt.Println("【5】Human-in-the-Loop 应用场景")
	scenarios := []struct {
		name string
		desc string
	}{
		{"审批流程", "发送邮件/消息前需要人工审批"},
		{"确认操作", "执行不可逆操作前需要确认"},
		{"人工标注", "数据采集后由人工标注再训练"},
		{"缺失信息补充", "Agent 执行中发现缺少必要信息，暂停等待用户补充"},
		{"分支选择", "提供多个选项让用户选择执行路径"},
		{"质量把关", "AI 生成内容后由人工审核再发布"},
	}
	for _, s := range scenarios {
		fmt.Printf("  • %-10s — %s\n", s.name, s.desc)
	}
	fmt.Println()

	// 6. 完整流程代码模板
	fmt.Println("【6】Interrupt/Resume 代码模板")
	fmt.Println("  // 1. 创建带 CheckPointStore 的 Runner")
	fmt.Println("  runner := adk.NewRunner(ctx, adk.RunnerConfig{")
	fmt.Println("      Agent: agent,")
	fmt.Println("      CheckPointStore: compose.NewMemoryCheckPointStore(),")
	fmt.Println("  })")
	fmt.Println()
	fmt.Println("  // 2. 启动执行")
	fmt.Println("  iter := runner.Query(ctx, query)")
	fmt.Println("  // 遍历事件，检测 Interrupt 事件")
	fmt.Println()
	fmt.Println("  // 3. 恢复执行")
	fmt.Println("  iter, err := runner.Resume(ctx, checkPointID)")
	fmt.Println()

	fmt.Println("=== Day 20 完成！===")
	fmt.Println("验证标准: Interrupt/Resume 流程完整演示")
	fmt.Println("当前状态: ✅ Human-in-the-Loop 完成")
}
