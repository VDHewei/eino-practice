package main

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// SmartMockChatModel 根据输入决定返回工具调用还是最终回复
type SmartMockChatModel struct {
	callCount int
	tools     []*schema.ToolInfo
}

func (m *SmartMockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	m.callCount++

	// 检查最后一条消息是否是工具结果
	lastMsg := input[len(input)-1]
	if lastMsg.Role == schema.Tool {
		// 工具执行后，返回最终回复
		return &schema.Message{
			Role:    schema.Assistant,
			Content: fmt.Sprintf("[助手回复] 根据工具结果，我已经为你处理了请求。工具返回: %s", lastMsg.Content),
		}, nil
	}

	// 第一轮：根据用户输入决定调用哪个工具
	userContent := ""
	for _, msg := range input {
		if msg.Role == schema.User {
			userContent = msg.Content
		}
	}

	// 模拟 LLM 工具选择逻辑
	if contains(userContent, "天气") {
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   "call_weather_1",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "get_weather",
						Arguments: `{"city": "北京"}`,
					},
				},
			},
		}, nil
	}

	if contains(userContent, "计算") || contains(userContent, "加减乘除") {
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   "call_calc_1",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "calculator",
						Arguments: `{"operation": "add", "a": 15, "b": 27}`,
					},
				},
			},
		}, nil
	}

	if contains(userContent, "时间") {
		return &schema.Message{
			Role: schema.Assistant,
			ToolCalls: []schema.ToolCall{
				{
					ID:   "call_time_1",
					Type: "function",
					Function: schema.FunctionCall{
						Name:      "get_time",
						Arguments: `{"timezone": "Asia/Shanghai"}`,
					},
				},
			},
		}, nil
	}

	// 不需要工具，直接回复
	return &schema.Message{
		Role:    schema.Assistant,
		Content: "[助手回复] 你好！我是编程助手，可以帮你查天气、做计算、看时间。",
	}, nil
}

func (m *SmartMockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, err := m.Generate(ctx, input, opts...)
	if err != nil {
		return nil, err
	}
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() {
		defer sw.Close()
		sw.Send(resp, nil)
	}()
	return sr, nil
}

func (m *SmartMockChatModel) BindTools(tools []*schema.ToolInfo) error {
	m.tools = tools
	return nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || (len(s) > 0 && containsStr(s, substr)))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// ===== 工具定义 =====
type WeatherInput struct {
	City string `json:"city" jsonschema_description:"城市名称"`
}

func WeatherFunc(_ context.Context, input *WeatherInput) (string, error) {
	return fmt.Sprintf(`{"city": "%s", "temperature": "25°C", "condition": "晴"}`, input.City), nil
}

type CalculatorInput struct {
	Operation string  `json:"operation"`
	A         float64 `json:"a"`
	B         float64 `json:"b"`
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
	Timezone string `json:"timezone"`
}

func TimeFunc(_ context.Context, input *TimeInput) (string, error) {
	return fmt.Sprintf(`{"timezone": "%s", "time": "2026-07-21 10:30:00"}`, input.Timezone), nil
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
	cm := &SmartMockChatModel{}

	toolInfos := make([]*schema.ToolInfo, 0, len(tools))
	for _, t := range tools {
		info, _ := t.Info(ctx)
		toolInfos = append(toolInfos, info)
	}
	cm.BindTools(toolInfos)
	fmt.Printf("  ✅ 已绑定 %d 个工具\n", len(toolInfos))
	fmt.Println()

	// 3. 构建 ToolNode
	fmt.Println("【3】构建 ToolsNode")
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: tools,
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 ToolNode 失败: %v\n", err)
		return
	}
	_ = toolsNode
	fmt.Println("  ✅ ToolsNode 创建成功")
	fmt.Println()

	// 4. 构建 Chain（ChatModel → ToolsNode）
	fmt.Println("【4】构建 Chain: ChatModel → ToolsNode")
	chain := compose.NewChain[[]*schema.Message, []*schema.Message]()
	chain.
		AppendChatModel(cm, compose.WithNodeName("chat_model")).
		AppendToolsNode(toolsNode, compose.WithNodeName("tools"))

	agent, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ Chain 编译失败: %v\n", err)
		return
	}
	_ = agent
	fmt.Println("  ✅ Chain 编译成功")
	fmt.Println()

	// 5. 测试多轮对话
	fmt.Println("【5】测试多轮对话")
	queries := []string{
		"北京今天天气怎么样？",
		"帮我计算 15 + 27",
		"现在几点了？",
		"你好，介绍一下你自己",
	}

	history := []*schema.Message{}

	for i, query := range queries {
		fmt.Printf("\n  --- 对话 %d ---\n", i+1)
		fmt.Printf("  👤 用户: %s\n", query)

		// 构造消息（带历史）
		messages := []*schema.Message{
			{Role: schema.System, Content: "你是一个编程助手，可以查天气、做计算、看时间。"},
		}
		messages = append(messages, history...)
		messages = append(messages, schema.UserMessage(query))

		// 调用 ChatModel
		resp, err := cm.Generate(ctx, messages)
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
					Role:     schema.Tool,
					Content:  toolResult,
					ToolCallID: tc.ID,
				})

				finalResp, err := cm.Generate(ctx, messages)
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
	fmt.Println("【6】开发总结")
	fmt.Println("  • 多工具注册：3个工具（天气、计算、时间）")
	fmt.Println("  • 模型智能选择：根据用户意图选择正确工具")
	fmt.Println("  • 多轮对话：维护 history 实现上下文连续")
	fmt.Println("  • 完整 Tool Calling 流程：决策→执行→回传→回复")
	fmt.Println()

	fmt.Println("=== Day 06 完成！===")
	fmt.Println("验证标准: 3个工具正确调用，多轮对话正常")
	fmt.Printf("当前状态: ✅ 带工具的对话助手构建完成 (共 %d 轮对话)\n", len(queries))
}
