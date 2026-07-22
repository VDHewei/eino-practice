package main

import (
	"context"
	"fmt"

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
			"city": {
				Type:     schema.String,
				Desc:     "城市名称，如：北京、上海",
				Required: true,
			},
			"unit": {
				Type:     schema.String,
				Desc:     "温度单位：celsius 或 fahrenheit",
				Required: false,
			},
		}),
	}, nil
}

func (w *WeatherTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	// 实际场景中这里会调用天气 API
	// 这里用模拟数据演示
	return fmt.Sprintf(`{"city": "北京", "temperature": "25°C", "condition": "晴", "humidity": "45%%"}`), nil
}

// ========== 方式二：utils.NewTool（手动 schema + 函数）==========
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

// ========== 方式三：utils.InferTool（自动推断 schema）==========
type TimeInput struct {
	Timezone string `json:"timezone" jsonschema_description:"时区，如 Asia/Shanghai"`
}

func TimeFunc(_ context.Context, input *TimeInput) (string, error) {
	tz := input.Timezone
	if tz == "" {
		tz = "UTC"
	}
	return fmt.Sprintf(`{"timezone": "%s", "time": "2026-07-21 10:30:00"}`, tz), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 05: 自定义 Tool 开发 ===")
	fmt.Println()

	// ===== 方式一：结构体实现 =====
	fmt.Println("【1】方式一：结构体实现 InvokableTool 接口")
	weatherTool := &WeatherTool{}

	// 获取工具信息
	wInfo, _ := weatherTool.Info(ctx)
	fmt.Printf("  工具名: %s\n", wInfo.Name)
	fmt.Printf("  描述: %s\n", wInfo.Desc)
	fmt.Printf("  参数:")
	if jSchema, err := wInfo.ParamsOneOf.ToJSONSchema(); err == nil && jSchema != nil {
		for name, prop := range jSchema.Properties {
			req := "可选"
			for _, r := range jSchema.Required {
				if r == name {
					req = "必填"
					break
				}
			}
			desc := ""
			if prop.Description != "" {
				desc = prop.Description
			}
			fmt.Printf("\n    - %s (%s, %s): %s", name, prop.Type, req, desc)
		}
	}
	fmt.Println()

	// 调用工具
	wResult, _ := weatherTool.InvokableRun(ctx, `{"city": "北京"}`)
	fmt.Printf("  调用结果: %s\n", wResult)
	fmt.Println()

	// ===== 方式二：utils.NewTool =====
	fmt.Println("【2】方式二：utils.NewTool（手动 schema + 函数）")
	calcInfo := &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行四则运算: add, subtract, multiply, divide",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operation": {
				Type:     schema.String,
				Desc:     "运算类型: add, subtract, multiply, divide",
				Required: true,
			},
			"a": {
				Type:     schema.Number,
				Desc:     "第一个操作数",
				Required: true,
			},
			"b": {
				Type:     schema.Number,
				Desc:     "第二个操作数",
				Required: true,
			},
		}),
	}
	calcTool := utils.NewTool(calcInfo, CalculatorFunc)

	cInfo, _ := calcTool.Info(ctx)
	fmt.Printf("  工具名: %s\n", cInfo.Name)
	fmt.Printf("  描述: %s\n", cInfo.Desc)

	// 测试各种运算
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
	fmt.Println("【3】方式三：utils.InferTool（自动从 struct 推断 schema）")
	timeTool, err := utils.InferTool("get_time", "获取指定时区的当前时间", TimeFunc)
	if err != nil {
		fmt.Printf("  ❌ InferTool 失败: %v\n", err)
		return
	}

	tInfo, _ := timeTool.Info(ctx)
	fmt.Printf("  工具名: %s\n", tInfo.Name)
	fmt.Printf("  描述: %s\n", tInfo.Desc)
	fmt.Printf("  参数（自动推断）:")
	if jSchema, err := tInfo.ParamsOneOf.ToJSONSchema(); err == nil && jSchema != nil {
		for name, prop := range jSchema.Properties {
			desc := ""
			if prop.Description != "" {
				desc = prop.Description
			}
			fmt.Printf("\n    - %s (%s): %s", name, prop.Type, desc)
		}
	}
	fmt.Println()

	tResult, _ := timeTool.InvokableRun(ctx, `{"timezone": "Asia/Shanghai"}`)
	fmt.Printf("  调用结果: %s\n", tResult)
	fmt.Println()

	// ===== Tool Calling 流程说明 =====
	fmt.Println("【4】Tool Calling 完整流程")
	fmt.Println("  1. 注册工具: chatModel.BindTools([]*schema.ToolInfo{...})")
	fmt.Println("  2. LLM 决策: 用户提问 → LLM 返回 ToolCalls")
	fmt.Println("  3. 参数提取: 解析 ToolCall.Arguments (JSON)")
	fmt.Println("  4. 工具执行: tool.InvokableRun(ctx, argumentsJSON)")
	fmt.Println("  5. 结果回传: 工具结果包装为 ToolMessage → 再次调用 LLM")
	fmt.Println("  6. 最终回复: LLM 基于工具结果生成回复")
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
	fmt.Println("验证标准: 3种工具创建方式全部可用")
	fmt.Println("当前状态: ✅ 自定义 Tool 开发完成")
}
