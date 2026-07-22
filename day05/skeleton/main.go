package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ========== 方式一：结构体实现 InvokableTool 接口 ==========
type WeatherTool struct{}

// TODO: 实现 Info() 方法，返回工具的 schema 信息
// 提示:
// func (w *WeatherTool) Info(_ context.Context) (*schema.ToolInfo, error) {
//     return &schema.ToolInfo{
//         Name: "get_weather",
//         Desc: "获取指定城市的天气信息",
//         ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
//             "city": {Type: schema.String, Desc: "城市名称", Required: true},
//         }),
//     }, nil
// }

// TODO: 实现 InvokableRun() 方法，执行工具逻辑
// 提示:
// func (w *WeatherTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
//     return `{"city": "北京", "temperature": "25°C", "condition": "晴"}`, nil
// }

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

// TODO: 实现 TimeFunc 函数
// 提示:
// func TimeFunc(_ context.Context, input *TimeInput) (string, error) {
//     tz := input.Timezone
//     if tz == "" { tz = "UTC" }
//     return fmt.Sprintf(`{"timezone": "%s", "time": "2026-07-22 10:00:00"}`, tz), nil
// }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 05: 自定义 Tool 开发 ===")
	fmt.Println()

	// ===== 方式一：结构体实现 =====
	fmt.Println("【1】方式一：结构体实现 InvokableTool 接口")
	// TODO: 创建 WeatherTool 实例并调用 Info 和 InvokableRun
	// 提示:
	//   weatherTool := &WeatherTool{}
	//   info, _ := weatherTool.Info(ctx)
	//   fmt.Printf("  工具名: %s\n", info.Name)
	//   result, _ := weatherTool.InvokableRun(ctx, `{"city": "北京"}`)
	//   fmt.Printf("  调用结果: %s\n", result)
	fmt.Println("  ⚠️  请完成 TODO: 实现 WeatherTool 并测试")
	fmt.Println()

	// ===== 方式二：utils.NewTool =====
	fmt.Println("【2】方式二：utils.NewTool（手动 schema + 函数）")
	calcInfo := &schema.ToolInfo{
		Name: "calculator",
		Desc: "执行四则运算: add, subtract, multiply, divide",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"operation": {Type: schema.String, Desc: "运算类型", Required: true},
			"a":         {Type: schema.Number, Desc: "第一个操作数", Required: true},
			"b":         {Type: schema.Number, Desc: "第二个操作数", Required: true},
		}),
	}
	calcTool := utils.NewTool(calcInfo, CalculatorFunc)
	cInfo, _ := calcTool.Info(ctx)
	fmt.Printf("  工具名: %s, 描述: %s\n", cInfo.Name, cInfo.Desc)
	result, _ := calcTool.InvokableRun(ctx, `{"operation": "add", "a": 10, "b": 5}`)
	fmt.Printf("  add(10, 5) → %s\n", result)
	fmt.Println()

	// ===== 方式三：utils.InferTool =====
	fmt.Println("【3】方式三：utils.InferTool（自动推断 schema）")
	// TODO: 使用 utils.InferTool 创建时间工具
	// 提示: timeTool, err := utils.InferTool("get_time", "获取指定时区的当前时间", TimeFunc)
	fmt.Println("  ⚠️  请完成 TODO: 使用 InferTool 创建时间工具")
	fmt.Println()

	// ===== Tool Calling 流程 =====
	fmt.Println("【4】Tool Calling 完整流程")
	// TODO: 创建 ChatModel 并绑定工具，测试 LLM 是否能选择正确的工具
	// 提示:
	//   cm, err := llm.NewChatModel(ctx)
	//   toolInfos := []*schema.ToolInfo{wInfo, cInfo, tInfo}
	//   cmWithTools, err := cm.WithTools(toolInfos)
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel 并绑定工具，测试 Tool Calling")
	fmt.Println()

	fmt.Println("=== Day 05 完成！===")
	fmt.Println("验证标准: 3种工具创建方式全部可用, Tool Calling 流程跑通")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = schema.UserMessage("")
}
