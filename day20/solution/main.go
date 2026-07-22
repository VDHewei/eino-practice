package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 带确认的邮件发送工具 =====

type SendEmailInput struct {
	To      string `json:"to" jsonschema_description:"收件人邮箱"`
	Subject string `json:"subject" jsonschema_description:"邮件主题"`
	Body    string `json:"body" jsonschema_description:"邮件正文"`
}

// SendEmailTool 使用结构体实现，包含 Interrupt 逻辑
type SendEmailTool struct{}

func (t *SendEmailTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "send_email",
		Desc: "发送邮件（发送前需要人工确认）",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"to":      {Type: schema.String, Desc: "收件人邮箱", Required: true},
			"subject": {Type: schema.String, Desc: "邮件主题", Required: true},
			"body":    {Type: schema.String, Desc: "邮件正文", Required: true},
		}),
	}, nil
}

func (t *SendEmailTool) InvokableRun(ctx context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	// 检查是否已被中断过（即是否是从中断恢复的）
	wasInterrupted, _, _ := compose.GetInterruptState[any](ctx)
	if !wasInterrupted {
		// 第一次调用：触发中断，请求确认
		return "", compose.CompositeInterrupt(ctx,
			fmt.Sprintf("确认发送邮件？参数: %s", argumentsInJSON),
			argumentsInJSON, // 保存状态
		)
	}
	// 恢复后：确认已通过，执行发送
	return fmt.Sprintf("✅ 邮件已发送: %s", argumentsInJSON), nil
}

// ===== 简单内存 CheckPointStore =====

type memoryStore struct {
	data []byte
}

func (m *memoryStore) Get(_ context.Context, _ string) ([]byte, bool, error) {
	if m.data != nil {
		return m.data, true, nil
	}
	return nil, false, nil
}

func (m *memoryStore) Set(_ context.Context, _ string, checkpoint []byte) error {
	m.data = checkpoint
	return nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 20: Human-in-the-Loop ===")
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

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	emailTool := &SendEmailTool{}
	searchTool, _ := utils.InferTool("search", "搜索信息", func(_ context.Context, input *struct {
		Query string `json:"query" jsonschema_description:"搜索关键词"`
	}) (string, error) {
		return fmt.Sprintf("搜索结果: 关于'%s'的信息。", input.Query), nil
	})
	fmt.Println("  ✅ 工具: send_email (带确认), search")
	fmt.Println()

	// 3. 创建 Agent
	fmt.Println("【3】创建带 Interrupt 的 Agent")
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "email_assistant",
		Description: "一个能发送邮件和搜索信息的助手",
		Instruction: "你是一个邮件助手。发送邮件时使用 send_email 工具。请用中文回复。",
		Model:       cm,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{emailTool, searchTool},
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

	// 4. 运行 Agent 并处理中断
	fmt.Println("【4】运行 Agent 并处理中断")
	store := &memoryStore{}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{
		Agent:           agent,
		CheckPointStore: store,
	})

	query := "帮我给 zhang@example.com 发一封关于项目进度的邮件"
	fmt.Printf("  用户: %s\n", query)

	checkpointID := "email-session-1"
	iter := runner.Query(ctx, query, adk.WithCheckPointID(checkpointID))

	interrupted := false
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			fmt.Printf("  ❌ 错误: %v\n", event.Err)
			continue
		}
		if event.Action != nil && event.Action.Interrupted != nil {
			fmt.Printf("  ⏸️  中断！需要确认: %v\n", event.Action.Interrupted.Data)
			interrupted = true
			break
		}
		if event.Output != nil && event.Output.MessageOutput != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			if msg != nil && msg.Content != "" {
				fmt.Printf("  💬 %s\n", msg.Content)
			}
		}
	}

	// 5. 人工确认后恢复
	if interrupted {
		fmt.Println()
		fmt.Println("  👤 人工审批: 确认发送")
		fmt.Println()

		fmt.Println("【5】从中断恢复")
		resumeIter, err := runner.Resume(ctx, checkpointID)
		if err != nil {
			fmt.Printf("  ❌ 恢复失败: %v\n", err)
		} else {
			for {
				event, ok := resumeIter.Next()
				if !ok {
					break
				}
				if event.Err != nil {
					fmt.Printf("  ❌ 恢复后错误: %v\n", event.Err)
					continue
				}
				if event.Output != nil && event.Output.MessageOutput != nil {
					msg, _ := event.Output.MessageOutput.GetMessage()
					if msg != nil && msg.Content != "" {
						toolName := event.Output.MessageOutput.ToolName
						if toolName != "" {
							fmt.Printf("  🔧 [%s] %s\n", toolName, msg.Content)
						} else {
							fmt.Printf("  💬 %s\n", msg.Content)
						}
					}
				}
			}
		}
	}
	fmt.Println()

	// 6. Interrupt/Resume 流程说明
	fmt.Println("【6】Interrupt/Resume 流程说明")
	fmt.Println("  1️⃣  Agent 执行工具，工具内部调用 Interrupt")
	fmt.Println("  2️⃣  Runner 捕获中断事件，保存 Checkpoint")
	fmt.Println("  3️⃣  事件中 Action.Interrupted 包含确认信息")
	fmt.Println("  4️⃣  人工审批后调用 runner.Resume(ctx, checkpointID)")
	fmt.Println("  5️⃣  Agent 从中断点恢复，工具继续执行")
	fmt.Println()

	// 7. 应用场景
	fmt.Println("【7】应用场景")
	fmt.Println("  • 📧 邮件发送前确认")
	fmt.Println("  • 💰 支付操作前审批")
	fmt.Println("  • 📝 数据修改前审核")
	fmt.Println("  • 🏷️  模型输出人工标注")
	fmt.Println("  • 🔍 搜索结果人工筛选")
	fmt.Println()

	fmt.Println("=== Day 20 完成！===")
	fmt.Println("验证标准: Interrupt 触发成功, 人工确认流程正确, Resume 恢复成功")
	fmt.Println("当前状态: ✅ Human-in-the-Loop 完成")
}
