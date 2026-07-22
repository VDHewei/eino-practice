package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	_ "github.com/cloudwego/eino/adk/prebuilt/supervisor"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
)

// ===== 工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf("搜索结果: 关于'%s'的详细信息。", input.Query), nil
}

type CalculatorInput struct {
	A float64 `json:"a" jsonschema_description:"第一个操作数"`
	B float64 `json:"b" jsonschema_description:"第二个操作数"`
}

func CalculatorFunc(_ context.Context, input *CalculatorInput) (string, error) {
	return fmt.Sprintf(`{"result": %.2f}`, input.A+input.B), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 18: Supervisor 模式 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建工具
	fmt.Println("【2】创建工具")
	// TODO: 使用 utils.InferTool 创建 search 和 calculator 工具
	fmt.Println("  ⚠️  请完成 TODO: 创建工具")
	fmt.Println()

	// 3. 创建研究专家 Agent
	fmt.Println("【3】创建研究专家 Agent")
	// TODO: 创建专门负责研究/搜索的专家 Agent
	// 提示:
	//   researchExpert, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "research_expert", Description: "研究专家",
	//       Instruction: "使用 search 工具搜索信息。", Model: cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{searchTool}},
	//       },
	//       MaxIterations: 3,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建研究专家")
	fmt.Println()

	// 4. 创建数学专家 Agent
	fmt.Println("【4】创建数学专家 Agent")
	// TODO: 创建专门负责计算的专家 Agent
	// 提示:
	//   mathExpert, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "math_expert", Description: "数学专家",
	//       Instruction: "使用 calculator 工具进行计算。", Model: cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{calcTool}},
	//       },
	//       MaxIterations: 3,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建数学专家")
	fmt.Println()

	// 5. 创建 Supervisor
	fmt.Println("【5】创建 Supervisor（协调者 Agent）")
	// TODO: 创建 Supervisor Agent 和 Supervisor 系统
	// 提示:
	//   supervisorAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "supervisor", Description: "协调者",
	//       Instruction: "研究问题转移到 research_expert，数学问题转移到 math_expert。",
	//       Model: cm, MaxIterations: 5,
	//   })
	//   supervisorSystem, err := supervisor.New(ctx, &supervisor.Config{
	//       Supervisor: supervisorAgent,
	//       SubAgents:  []adk.Agent{researchExpert, mathExpert},
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建 Supervisor 系统")
	fmt.Println()

	// 6. 运行 Supervisor 系统
	fmt.Println("【6】运行 Supervisor 系统")
	// TODO: 创建 Runner 并运行
	fmt.Println("  ⚠️  请完成 TODO: 运行 Supervisor 系统")
	fmt.Println()

	// 7. Supervisor 模式说明
	fmt.Println("【7】Supervisor 模式说明")
	fmt.Println("  • Supervisor 是协调者，负责路由决策")
	fmt.Println("  • 子 Agent 只能与 Supervisor 通信（不能直接互聊）")
	fmt.Println("  • 子 Agent 完成任务后自动返回 Supervisor")
	fmt.Println()

	// 8. Sequential / Parallel Agent 说明
	fmt.Println("【8】Sequential / Parallel Agent 说明")
	fmt.Println("  • SequentialAgent: 子 Agent 依次顺序执行")
	fmt.Println("  • ParallelAgent: 子 Agent 并行执行，结果合并")
	fmt.Println("  • 适合不需要 LLM 决策的确定性流程")
	fmt.Println()

	fmt.Println("=== Day 18 完成！===")
	fmt.Println("验证标准: 专家 Agent 创建成功, Supervisor 组装成功, 路由正确")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	_ = ctx
	_ = llm.DefaultConfig
	_ = compose.ToolsNodeConfig{}
}
