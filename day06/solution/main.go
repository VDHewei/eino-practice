package main

import (
	"context"
	"fmt"
	"time"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ===== 工具定义 =====

type WeatherInput struct {
	City string `json:"city" jsonschema_description:"城市名称"`
}

func WeatherFunc(_ context.Context, input *WeatherInput) (string, error) {
	return fmt.Sprintf(`{"city": "%s", "temperature": "25°C", "condition": "晴"}`, input.City), nil
}

type CalculatorInput struct {
	Operation string  `json:"operation" jsonschema_description:"运算: add, subtract, multiply, divide"`
	A         float64 `json:"a" jsonschema_description:"第一个操作数"`
	B         float64 `json:"b" jsonschema_description:"第二个操作数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	var result float64
	switch input.Operation {
	case "add":
		result = input.A + input.B
	case "subtract":
		result = input.A - input.B
	case "multiply":
		result = input.A * input.B
	case "divide":
		result = input.A / input.B
	}
	return fmt.Sprintf(`{"result": %.2f}`, result), nil
}

type TimeInput struct {
	Timezone string `json:"timezone" jsonschema_description:"时区，如 Asia/Shanghai"`
}

func TimeFunc(_ context.Context, input *TimeInput) (string, error) {
	now := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf(`{"timezone": "%s", "time": "%s"}`, input.Timezone, now), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 06: 带工具的对话助手 ===")
	fmt.Println()

	// 1. 创建工具
	fmt.Println("【1】创建工具集")
	weatherTool, _ := utils.InferTool("get_weather", "获取城市天气", WeatherFunc)
	calcTool, _ := utils.InferTool("calculator", "四则运算", CalculatorFunc)
	timeTool, _ := utils.InferTool("get_time", "获取当前时间", TimeFunc)

	tools := []tool.BaseTool{weatherTool, calcTool, timeTool}
	for _, t := range tools {
		info, _ := t.Info(ctx)
		fmt.Printf("  ✅ 工具: %s — %s\n", info.Name, info.Desc)
	}
	fmt.Println()

	// 2. 创建 ChatModel 并绑定工具
	fmt.Println("【2】创建 ChatModel 并绑定工具")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	toolInfos := make([]*schema.ToolInfo, 0, len(tools))
	for _, t := range tools {
		info, _ := t.Info(ctx)
		toolInfos = append(toolInfos, info)
	}

	cmWithTools, err := cm.WithTools(toolInfos)
	if err != nil {
		fmt.Printf("  ❌ WithTools 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 已绑定 %d 个工具\n", len(toolInfos))
	fmt.Println()

	// 3. 多轮对话
	fmt.Println("【3】多轮对话测试")
	queries := []string{
		"北京今天天气怎么样？",
		"帮我计算 15 + 27",
		"现在几点了？",
		"你好，介绍一下你自己",
	}

	history := []*schema.Message{}
	systemPrompt := "你是一个编程助手，可以查天气、做计算、看时间。根据用户问题选择合适的工具。如果不需要工具，直接回答。"

	for i, query := range queries {
		fmt.Printf("\n  --- 对话 %d ---\n", i+1)
		fmt.Printf("  👤 用户: %s\n", query)

		// 构造消息（带历史）
		messages := []*schema.Message{
			{Role: schema.System, Content: systemPrompt},
		}
		messages = append(messages, history...)
		messages = append(messages, schema.UserMessage(query))

		// 调用 ChatModel
		resp, err := cmWithTools.Generate(ctx, messages)
		if err != nil {
			fmt.Printf("  ❌ 调用失败: %v\n", err)
			continue
		}

		// 检查是否有工具调用
		if len(resp.ToolCalls) > 0 {
			for _, tc := range resp.ToolCalls {
				fmt.Printf("  🔧 模型选择工具: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)

				// 执行工具
				var toolResult string
				for _, t := range tools {
					info, _ := t.Info(ctx)
					if info.Name == tc.Function.Name {
						toolResult, err = t.(tool.InvokableTool).InvokableRun(ctx, tc.Function.Arguments)
						if err != nil {
							toolResult = fmt.Sprintf(`{"error": "%v"}`, err)
						}
						break
					}
				}
				fmt.Printf("  📤 工具结果: %s\n", toolResult)

				// 将工具结果加入消息，再次调用模型
				messages = append(messages, resp)
				messages = append(messages, &schema.Message{
					Role:       schema.Tool,
					Content:    toolResult,
					ToolCallID: tc.ID,
				})

				finalResp, err := cmWithTools.Generate(ctx, messages)
				if err != nil {
					fmt.Printf("  ❌ 二次调用失败: %v\n", err)
					continue
				}
				fmt.Printf("  🤖 助手: %s\n", finalResp.Content)

				// 更新历史
				history = append(history, schema.UserMessage(query), finalResp)
			}
		} else {
			fmt.Printf("  🤖 助手: %s\n", resp.Content)
			history = append(history, schema.UserMessage(query), resp)
		}
	}

	fmt.Println()
	fmt.Println("【4】开发总结")
	fmt.Println("  • 多工具注册：3个工具（天气、计算、时间）")
	fmt.Println("  • 模型智能选择：根据用户意图选择正确工具")
	fmt.Println("  • 多轮对话：维护 history 实现上下文连续")
	fmt.Println("  • 完整 Tool Calling 流程：决策→执行→回传→回复")
	fmt.Println()

	fmt.Println("=== Day 06 完成！===")
	fmt.Println("验证标准: 3个工具正确调用，多轮对话正常")
	fmt.Printf("当前状态: ✅ 带工具的对话助手构建完成 (共 %d 轮对话)\n", len(queries))
}
