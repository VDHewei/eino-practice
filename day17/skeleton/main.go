package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	_ "github.com/cloudwego/eino/adk/prebuilt/deep"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	results := map[string]string{
		"eino":  "Eino 是 CloudWeGo 推出的 Go AI Agent 框架，提供组件化、编排和 ADK 能力。",
		"agent": "AI Agent 是能够自主推理和行动的智能体，通过 ReAct 循环与工具交互。",
	}
	if result, ok := results[input.Query]; ok {
		return result, nil
	}
	return fmt.Sprintf("搜索结果: 关于'%s'的综合信息。", input.Query), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 17: Deep Agent 模式 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	// TODO: 使用 utils.InferTool 创建 search 工具
	fmt.Println("  ⚠️  请完成 TODO: 创建工具")
	fmt.Println()

	// 3. 创建子 Agent
	fmt.Println("【3】创建子 Agent")
	// TODO: 创建一个研究子 Agent
	// 提示:
	//   researchSubAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "research_sub", Description: "研究员",
	//       Instruction: "搜索信息并整理结果。", Model: cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{searchTool}},
	//       },
	//       MaxIterations: 3,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建子 Agent")
	fmt.Println()

	// 4. 使用 deep.New 创建 Deep Agent
	fmt.Println("【4】使用 deep.New 创建 Deep Agent")
	// TODO: 使用 deep.New 创建 Deep Agent
	// 提示:
	//   deepAgent, err := deep.New(ctx, &deep.Config{
	//       Name: "deep_researcher", Description: "深度研究员",
	//       ChatModel: cm, Instruction: "分解复杂任务并逐个完成。", 
	//       SubAgents: []adk.Agent{researchSubAgent},
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{searchTool}},
	//       },
	//       MaxIteration: 5,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建 Deep Agent")
	fmt.Println()

	// 5. 运行 Deep Agent
	fmt.Println("【5】运行 Deep Agent")
	// TODO: 创建 Runner 并运行
	fmt.Println("  ⚠️  请完成 TODO: 运行 Deep Agent")
	fmt.Println()

	// 6. Deep Agent 内置能力说明
	fmt.Println("【6】Deep Agent 内置能力")
	fmt.Println("  • write_todos: 任务分解和进度追踪工具")
	fmt.Println("  • task: 子 Agent 委托工具（自动路由到合适的子 Agent）")
	fmt.Println("  • 内置 Prompt: 教导模型如何高效使用工具")
	fmt.Println("  • 自动上下文管理: 大输出自动保存")
	fmt.Println()

	// 7. Deep Agent vs Supervisor 对比
	fmt.Println("【7】Deep Agent vs Supervisor 对比")
	fmt.Println("  Deep Agent:  内置任务分解+委托+进度追踪，适合复杂多步骤任务")
	fmt.Println("  Supervisor:  Supervisor 路由决策，适合需要统一协调的场景")
	fmt.Println()

	fmt.Println("=== Day 17 完成！===")
	fmt.Println("验证标准: Deep Agent 创建成功, 搜索工具被调用, 任务被分解")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	_ = ctx
	_ = llm.DefaultConfig
	_ = compose.ToolsNodeConfig{}
}
