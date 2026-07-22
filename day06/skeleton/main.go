package main

import (
	"context"
	"fmt"
	"time"

	"eino-practice/pkg/llm"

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
	// TODO: 使用 utils.InferTool 创建 3 个工具
	// 提示:
	//   weatherTool, _ := utils.InferTool("get_weather", "获取城市天气", WeatherFunc)
	//   calcTool, _ := utils.InferTool("calculator", "四则运算", CalculatorFunc)
	//   timeTool, _ := utils.InferTool("get_time", "获取当前时间", TimeFunc)
	//   tools := []tool.BaseTool{weatherTool, calcTool, timeTool}
	fmt.Println("  ⚠️  请完成 TODO: 创建 3 个工具")
	fmt.Println()

	// 2. 创建 ChatModel 并绑定工具
	fmt.Println("【2】创建 ChatModel 并绑定工具")
	// TODO: 创建 ChatModel，收集工具信息，使用 WithTools 绑定
	// 提示:
	//   cm, err := llm.NewChatModel(ctx)
	//   toolInfos := make([]*schema.ToolInfo, 0, len(tools))
	//   for _, t := range tools { info, _ := t.Info(ctx); toolInfos = append(toolInfos, info) }
	//   cmWithTools, err := cm.WithTools(toolInfos)
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel 并绑定工具")
	fmt.Println()

	// 3. 多轮对话测试
	fmt.Println("【3】多轮对话测试")
	// TODO: 实现多轮对话，维护 history
	// 提示:
	//   history := []*schema.Message{}
	//   for _, query := range queries {
	//       messages := []*schema.Message{{Role: schema.System, Content: "你是一个编程助手..."}}
	//       messages = append(messages, history...)
	//       messages = append(messages, schema.UserMessage(query))
	//       resp, err := cmWithTools.Generate(ctx, messages)
	//       if len(resp.ToolCalls) > 0 { /* 执行工具，回传结果 */ }
	//       history = append(history, schema.UserMessage(query), finalResp)
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 实现多轮对话")
	fmt.Println()

	fmt.Println("=== Day 06 完成！===")
	fmt.Println("验证标准: 3个工具正确调用，多轮对话正常")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = schema.UserMessage("")
}
