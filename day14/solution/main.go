package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ========== 定义工具 ==========

type WeatherInput struct {
	City string `json:"city" jsonschema_description:"城市名称，如：北京、上海"`
}

func WeatherFunc(_ context.Context, input *WeatherInput) (string, error) {
	return fmt.Sprintf(`{"city": "%s", "temperature": "25°C", "condition": "晴", "humidity": "45%%"}`, input.City), nil
}

type CalculatorInput struct {
	Operation string  `json:"operation" jsonschema_description:"运算类型: add, subtract, multiply, divide"`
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
		if input.B == 0 {
			return "", fmt.Errorf("division by zero")
		}
		result = input.A / input.B
	default:
		return "", fmt.Errorf("unknown operation: %s", input.Operation)
	}
	return fmt.Sprintf(`{"operation": "%s", "result": %.2f}`, input.Operation, result), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 14: Agent 基础 ===")
	fmt.Println()

	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// ========== 1. 创建工具 ==========
	fmt.Println("【1】创建工具")
	weatherTool, err := utils.InferTool("get_weather", "获取指定城市的天气信息", WeatherFunc)
	if err != nil {
		fmt.Printf("  ❌ 创建天气工具失败: %v\n", err)
		return
	}
	calcTool, err := utils.InferTool("calculator", "执行四则运算", CalculatorFunc)
	if err != nil {
		fmt.Printf("  ❌ 创建计算器工具失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ 天气工具 (get_weather) 创建成功")
	fmt.Println("  ✅ 计算器工具 (calculator) 创建成功")
	fmt.Println()

	// ========== 2. 手动 Tool Calling 循环 ==========
	fmt.Println("【2】手动 Tool Calling 循环（ReAct 的核心）")

	wInfo, _ := weatherTool.Info(ctx)
	cInfo, _ := calcTool.Info(ctx)
	cmWithTools, err := cm.WithTools([]*schema.ToolInfo{wInfo, cInfo})
	if err != nil {
		fmt.Printf("  ❌ WithTools 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 已绑定 %d 个工具\n", 2)

	tools := []tool.BaseTool{weatherTool, calcTool}

	// 测试天气查询
	query := "北京今天天气怎么样？"
	fmt.Printf("  用户: %s\n", query)

	messages := []*schema.Message{
		{Role: schema.System, Content: "你是一个智能助手，可以查天气和做计算。请根据用户问题选择合适的工具。"},
		{Role: schema.User, Content: query},
	}

	// 第一轮：LLM 决定是否调用工具
	resp, err := cmWithTools.Generate(ctx, messages)
	if err != nil {
		fmt.Printf("  ❌ 第一轮调用失败: %v\n", err)
		return
	}

	if len(resp.ToolCalls) > 0 {
		messages = append(messages, resp)
		for _, tc := range resp.ToolCalls {
			fmt.Printf("  🔧 工具调用: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)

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
			messages = append(messages, schema.ToolMessage(toolResult, tc.ID, schema.WithToolName(tc.Function.Name)))
		}

		// 第二轮：LLM 基于工具结果生成最终回复
		finalResp, err := cmWithTools.Generate(ctx, messages)
		if err != nil {
			fmt.Printf("  ❌ 第二轮调用失败: %v\n", err)
			return
		}
		fmt.Printf("  🤖 最终回复: %s\n", finalResp.Content)
	} else {
		fmt.Printf("  🤖 直接回复: %s\n", resp.Content)
	}
	fmt.Println()

	// 测试计算器
	query2 := "帮我计算 15 + 27"
	fmt.Printf("  用户: %s\n", query2)
	messages2 := []*schema.Message{
		{Role: schema.System, Content: "你是一个智能助手，可以查天气和做计算。请根据用户问题选择合适的工具。"},
		{Role: schema.User, Content: query2},
	}

	resp2, err := cmWithTools.Generate(ctx, messages2)
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}

	if len(resp2.ToolCalls) > 0 {
		messages2 = append(messages2, resp2)
		for _, tc := range resp2.ToolCalls {
			fmt.Printf("  🔧 工具调用: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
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
			messages2 = append(messages2, schema.ToolMessage(toolResult, tc.ID, schema.WithToolName(tc.Function.Name)))
		}
		finalResp2, err := cmWithTools.Generate(ctx, messages2)
		if err != nil {
			fmt.Printf("  ❌ 第二轮调用失败: %v\n", err)
			return
		}
		fmt.Printf("  🤖 最终回复: %s\n", finalResp2.Content)
	} else {
		fmt.Printf("  🤖 直接回复: %s\n", resp2.Content)
	}
	fmt.Println()

	// ========== 3. 使用 ToolsNode ==========
	fmt.Println("【3】使用 ToolsNode 批量执行工具")
	toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
		Tools: []tool.BaseTool{weatherTool, calcTool},
	})
	if err != nil {
		fmt.Printf("  ❌ 创建 ToolsNode 失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ ToolsNode 创建成功")

	// 模拟 LLM 返回的工具调用消息
	assistantMsg := &schema.Message{
		Role: schema.Assistant,
		ToolCalls: []schema.ToolCall{
			{ID: "call_1", Function: schema.FunctionCall{Name: "get_weather", Arguments: `{"city": "上海"}`}},
			{ID: "call_2", Function: schema.FunctionCall{Name: "calculator", Arguments: `{"operation": "add", "a": 10, "b": 5}`}},
		},
	}

	toolResults, err := toolsNode.Invoke(ctx, assistantMsg)
	if err != nil {
		fmt.Printf("  ❌ ToolsNode 执行失败: %v\n", err)
		return
	}

	fmt.Printf("  ✅ 执行 %d 个工具调用:\n", len(toolResults))
	for i, result := range toolResults {
		fmt.Printf("  工具结果[%d]: %s\n", i, result.Content)
	}
	fmt.Println()

	// ========== 4. ReAct 模式说明 ==========
	fmt.Println("【4】ReAct 模式说明")
	fmt.Println("  ReAct = Reasoning + Acting")
	fmt.Println("  循环过程：")
	fmt.Println("  1. 思考(Reasoning): LLM 分析问题，决定下一步行动")
	fmt.Println("  2. 行动(Acting): LLM 选择工具并生成调用参数")
	fmt.Println("  3. 观察(Observation): 执行工具，获取结果")
	fmt.Println("  4. 重复 1-3，直到 LLM 认为可以给出最终答案")
	fmt.Println()
	fmt.Println("  在 Eino 中的实现方式：")
	fmt.Println("  • 手动循环：自己管理消息历史和 Tool Calling 流程")
	fmt.Println("  • ToolsNode：自动执行工具调用，批量处理 ToolCalls")
	fmt.Println("  • Graph 循环：用 Graph 编排 LLM → ToolsNode → 判断循环")
	fmt.Println()

	fmt.Println("=== Day 14 完成！===")
	fmt.Println("验证标准: Tool Calling 循环正确工作, 工具结果回传成功")
	fmt.Println("当前状态: ✅ Agent 基础完成")
}
