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

// ========== 方式一：结构体实现 InvokableTool 接口 ==========
type WeatherTool struct{}

func (w *WeatherTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "get_weather",
		Desc: "获取指定城市的天气信息",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"city": {Type: schema.String, Desc: "城市名称，如：北京、上海", Required: true},
			"unit": {Type: schema.String, Desc: "温度单位：celsius 或 fahrenheit", Required: false},
		}),
	}, nil
}

func (w *WeatherTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	return fmt.Sprintf(`{"city": "北京", "temperature": "25°C", "condition": "晴", "humidity": "45%%"}`), nil
}

// ========== 方式二：utils.NewTool ==========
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

// ========== 方式三：utils.InferTool ==========
type TimeInput struct {
	Timezone string `json:"timezone" jsonschema_description:"时区，如 Asia/Shanghai"`
}

func TimeFunc(_ context.Context, input *TimeInput) (string, error) {
	tz := input.Timezone
	if tz == "" {
		tz = "UTC"
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	return fmt.Sprintf(`{"timezone": "%s", "time": "%s"}`, tz, now), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 05: 自定义 Tool 开发 ===")
	fmt.Println()

	// ===== 方式一：结构体实现 =====
	fmt.Println("【1】方式一：结构体实现 InvokableTool 接口")
	weatherTool := &WeatherTool{}
	wInfo, _ := weatherTool.Info(ctx)
	fmt.Printf("  工具名: %s\n", wInfo.Name)
	fmt.Printf("  描述: %s\n", wInfo.Desc)
	wResult, _ := weatherTool.InvokableRun(ctx, `{"city": "北京"}`)
	fmt.Printf("  调用结果: %s\n", wResult)
	fmt.Println()

	// ===== 方式二：utils.NewTool =====
	fmt.Println("【2】方式二：utils.NewTool（手动 schema + 函数）")
	calcInfo := &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行四则运算: add, subtract, multiply, divide",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operation": {Type: schema.String, Desc: "运算类型: add, subtract, multiply, divide", Required: true},
			"a":         {Type: schema.Number, Desc: "第一个操作数", Required: true},
			"b":         {Type: schema.Number, Desc: "第二个操作数", Required: true},
		}),
	}
	calcTool := utils.NewTool(calcInfo, CalculatorFunc)
	cInfo, _ := calcTool.Info(ctx)
	fmt.Printf("  工具名: %s, 描述: %s\n", cInfo.Name, cInfo.Desc)

	operations := []struct {
		op    string
		a, b  float64
	}{
		{"add", 10, 5},
		{"subtract", 10, 3},
		{"multiply", 4, 7},
		{"divide", 20, 4},
	}
	for _, op := range operations {
		result, _ := calcTool.InvokableRun(ctx,
			fmt.Sprintf(`{"operation": "%s", "a": %.0f, "b": %.0f}`, op.op, op.a, op.b))
		fmt.Printf("  %s(%.0f, %.0f) → %s\n", op.op, op.a, op.b, result)
	}
	fmt.Println()

	// ===== 方式三：utils.InferTool =====
	fmt.Println("【3】方式三：utils.InferTool（自动推断 schema）")
	timeTool, err := utils.InferTool("get_time", "获取指定时区的当前时间", TimeFunc)
	if err != nil {
		fmt.Printf("  ❌ InferTool 失败: %v\n", err)
		return
	}
	tInfo, _ := timeTool.Info(ctx)
	fmt.Printf("  工具名: %s, 描述: %s\n", tInfo.Name, tInfo.Desc)
	tResult, _ := timeTool.InvokableRun(ctx, `{"timezone": "Asia/Shanghai"}`)
	fmt.Printf("  调用结果: %s\n", tResult)
	fmt.Println()

	// ===== Tool Calling 流程 =====
	fmt.Println("【4】Tool Calling 完整流程")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// 收集所有工具信息
	toolInfos := []*schema.ToolInfo{wInfo, cInfo, tInfo}

	// 使用 WithTools 绑定工具
	cmWithTools, err := cm.WithTools(toolInfos)
	if err != nil {
		fmt.Printf("  ❌ WithTools 失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ 已绑定 %d 个工具\n", len(toolInfos))

	// 测试 LLM 是否选择正确的工具
	queries := []string{
		"北京今天天气怎么样？",
		"帮我计算 15 + 27",
	}

	tools := []tool.BaseTool{weatherTool, calcTool, timeTool}

	for _, query := range queries {
		fmt.Printf("\n  用户: %s\n", query)
		resp, err := cmWithTools.Generate(ctx, []*schema.Message{
			{Role: schema.System, Content: "你是一个编程助手，可以查天气、做计算、看时间。根据用户的问题选择合适的工具。"},
			{Role: schema.User, Content: query},
		})
		if err != nil {
			fmt.Printf("  ❌ Generate 失败: %v\n", err)
			continue
		}

		if len(resp.ToolCalls) > 0 {
			for _, tc := range resp.ToolCalls {
				fmt.Printf("  🔧 LLM 选择工具: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)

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

				// 将工具结果回传给 LLM
				messages := []*schema.Message{
					{Role: schema.System, Content: "你是一个编程助手，可以查天气、做计算、看时间。"},
					{Role: schema.User, Content: query},
					resp,
					{Role: schema.Tool, Content: toolResult, ToolCallID: tc.ID},
				}
				finalResp, err := cmWithTools.Generate(ctx, messages)
				if err != nil {
					fmt.Printf("  ❌ 二次调用失败: %v\n", err)
					continue
				}
				fmt.Printf("  🤖 最终回复: %s\n", finalResp.Content)
			}
		} else {
			fmt.Printf("  🤖 直接回复: %s\n", resp.Content)
		}
	}
	fmt.Println()

	// ===== 三种方式对比 =====
	fmt.Println("【5】三种工具创建方式对比")
	fmt.Println("  ┌──────────────┬────────────────────┬──────────────────────┐")
	fmt.Println("  │ 方式          │ 适用场景            │ 特点                  │")
	fmt.Println("  ├──────────────┼────────────────────┼──────────────────────┤")
	fmt.Println("  │ 结构体实现    │ 复杂工具，需要状态   │ 最灵活，代码量最多     │")
	fmt.Println("  │ utils.NewTool │ 手动控制 schema     │ 灵活，schema 可定制   │")
	fmt.Println("  │ utils.InferTool│ 简单函数工具       │ 最简洁，自动推断 schema│")
	fmt.Println("  └──────────────┴────────────────────┴──────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 05 完成！===")
	fmt.Println("验证标准: 3种工具创建方式全部可用, Tool Calling 流程跑通")
	fmt.Println("当前状态: ✅ 自定义 Tool 开发完成")
}
