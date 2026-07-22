package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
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
	// TODO: 在发送邮件前触发 Interrupt 请求人工确认
	// 提示:
	//   wasInterrupted, _, _ := compose.GetInterruptState[any](ctx)
	//   if !wasInterrupted {
	//       // 第一次调用：触发中断，请求确认
	//       return "", compose.CompositeInterrupt(ctx,
	//           fmt.Sprintf("确认发送邮件给 %s？", argumentsInJSON),
	//           argumentsInJSON, // 保存状态
	//       )
	//   }
	//   // 恢复后：确认已通过，执行发送
	//   return fmt.Sprintf("✅ 邮件已发送: %s", argumentsInJSON), nil
	fmt.Println("  ⚠️  请完成 TODO: 在 SendEmailTool.InvokableRun 中实现 Interrupt 逻辑")
	return fmt.Sprintf("邮件发送模拟: %s", argumentsInJSON), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 20: Human-in-the-Loop ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	emailTool := &SendEmailTool{}
	// TODO: 用 utils.InferTool 创建 search 工具
	fmt.Println("  ✅ 工具: send_email (带确认), search")
	fmt.Println()

	// 3. 创建 Agent
	fmt.Println("【3】创建带 Interrupt 的 Agent")
	// TODO: 创建 ChatModelAgent，绑定邮件工具和搜索工具
	// 提示:
	//   agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "email_assistant", Description: "邮件助手",
	//       Instruction: "发送邮件时使用 send_email 工具。", Model: cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{emailTool, searchTool}},
	//       },
	//       MaxIterations: 5,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建 Agent")
	fmt.Println()

	// 4. 运行 Agent 并处理中断
	fmt.Println("【4】运行 Agent 并处理中断")
	// TODO: 创建 Runner（带 CheckPointStore），运行 Agent，处理中断
	// 提示:
	//   store := &memoryStore{}
	//   runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent, CheckPointStore: store})
	//   iter := runner.Query(ctx, "帮我发一封邮件", adk.WithCheckPointID("session-1"))
	//   for { event, ok := iter.Next(); if !ok { break }
	//       if event.Action != nil && event.Action.Interrupted != nil {
	//           // 处理中断，人工确认后调用 runner.Resume
	//       }
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 运行 Agent 并处理中断")
	fmt.Println()

	// 5. Interrupt/Resume 流程说明
	fmt.Println("【5】Interrupt/Resume 流程说明")
	fmt.Println("  1️⃣  Agent 执行工具，工具内部调用 Interrupt")
	fmt.Println("  2️⃣  Runner 捕获中断事件，保存 Checkpoint")
	fmt.Println("  3️⃣  事件中 Action.Interrupted 包含确认信息")
	fmt.Println("  4️⃣  人工审批后调用 runner.Resume(ctx, checkpointID)")
	fmt.Println("  5️⃣  Agent 从中断点恢复，工具继续执行")
	fmt.Println()

	// 6. 应用场景
	fmt.Println("【6】应用场景")
	fmt.Println("  • 📧 邮件发送前确认")
	fmt.Println("  • 💰 支付操作前审批")
	fmt.Println("  • 📝 数据修改前审核")
	fmt.Println("  • 🏷️  模型输出人工标注")
	fmt.Println()

	fmt.Println("=== Day 20 完成！===")
	fmt.Println("验证标准: Interrupt 触发成功, 人工确认流程正确, Resume 恢复成功")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	_ = ctx
	_ = llm.DefaultConfig
	_ = compose.ToolsNodeConfig{}
	_ = schema.UserMessage
}
