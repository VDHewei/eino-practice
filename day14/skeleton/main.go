package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
)

// ========== 定义工具 ==========

// WeatherInput 天气工具输入
type WeatherInput struct {
	City string `json:"city" jsonschema_description:"城市名称，如：北京、上海"`
}

// TODO: 实现 WeatherFunc 函数
// 提示:
// func WeatherFunc(_ context.Context, input *WeatherInput) (string, error) {
//     return fmt.Sprintf(`{"city": "%s", "temperature": "25°C", "condition": "晴"}`, input.City), nil
// }

// CalculatorInput 计算器工具输入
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
	// TODO: 使用 utils.InferTool 创建工具
	// 提示:
	//   weatherTool, _ := utils.InferTool("get_weather", "获取指定城市的天气信息", WeatherFunc)
	//   calcTool, _ := utils.InferTool("calculator", "执行四则运算", CalculatorFunc)
	fmt.Println("  ⚠️  请完成 TODO: 创建工具")
	fmt.Println()

	// ========== 2. 手动 Tool Calling 循环 ==========
	fmt.Println("【2】手动 Tool Calling 循环（ReAct 的核心）")
	// TODO: 实现手动 Tool Calling 循环
	// 提示:
	//   // 1. 绑定工具到 ChatModel
	//   wInfo, _ := weatherTool.Info(ctx)
	//   cInfo, _ := calcTool.Info(ctx)
	//   cmWithTools, _ := cm.WithTools([]*schema.ToolInfo{wInfo, cInfo})
	//
	//   // 2. 构造初始消息
	//   messages := []*schema.Message{
	//       {Role: schema.System, Content: "你是一个助手，可以查天气和做计算。"},
	//       {Role: schema.User, Content: "北京今天天气怎么样？"},
	//   }
	//
	//   // 3. 第一轮：LLM 决定是否调用工具
	//   resp, _ := cmWithTools.Generate(ctx, messages)
	//
	//   // 4. 如果有 ToolCalls，执行工具并回传结果
	//   if len(resp.ToolCalls) > 0 {
	//       for _, tc := range resp.ToolCalls {
	//           fmt.Printf("  🔧 工具调用: %s(%s)\n", tc.Function.Name, tc.Function.Arguments)
	//           // 执行工具...
	//           // messages = append(messages, resp, toolResultMsg)
	//       }
	//       // 5. 第二轮：LLM 基于工具结果生成最终回复
	//       finalResp, _ := cmWithTools.Generate(ctx, messages)
	//       fmt.Printf("  🤖 最终回复: %s\n", finalResp.Content)
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 实现手动 Tool Calling 循环")
	fmt.Println()

	// ========== 3. 使用 ToolsNode ==========
	fmt.Println("【3】使用 ToolsNode 批量执行工具")
	// TODO: 创建 ToolsNode 并使用
	// 提示:
	//   toolsNode, err := compose.NewToolNode(ctx, &compose.ToolsNodeConfig{
	//       Tools: []tool.BaseTool{weatherTool, calcTool},
	//   })
	//   // ToolsNode 接收 AssistantMessage（含 ToolCalls），返回 ToolMessage 数组
	fmt.Println("  ⚠️  请完成 TODO: 使用 ToolsNode")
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
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = compose.WithNodeName
	_ = tool.BaseTool(nil)
	_ = cm
}
