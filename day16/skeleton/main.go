package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	_ "github.com/cloudwego/eino/adk"
	_ "github.com/cloudwego/eino/components/tool"
	_ "github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ===== 共享工具定义 =====

type SearchInput struct {
	Query string `json:"query" jsonschema_description:"搜索关键词"`
}

func SearchFunc(_ context.Context, input *SearchInput) (string, error) {
	return fmt.Sprintf("搜索结果: 关于'%s'的详细信息和最新研究进展。", input.Query), nil
}

type CodeRunInput struct {
	Code string `json:"code" jsonschema_description:"要执行的Go代码片段"`
}

func CodeRunFunc(_ context.Context, input *CodeRunInput) (string, error) {
	return fmt.Sprintf("代码执行成功: %s (输出: OK)", input.Code), nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 16: Multi-Agent 编排 ===")
	fmt.Println()

	// 1. 创建 ChatModel
	fmt.Println("【1】创建 ChatModel")
	// TODO: 使用 llm.NewChatModel(ctx) 创建 ChatModel
	fmt.Println("  ⚠️  请完成 TODO: 创建 ChatModel")
	fmt.Println()

	// 2. 创建共享工具
	fmt.Println("【2】创建共享工具")
	// TODO: 使用 utils.InferTool 创建 search 和 run_code 工具
	fmt.Println("  ⚠️  请完成 TODO: 创建共享工具")
	fmt.Println()

	// 3. 创建研究 Agent
	fmt.Println("【3】创建研究 Agent")
	// TODO: 创建专门负责研究/搜索的 Agent
	// 提示:
	//   researchAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name:        "researcher",
	//       Description: "负责搜索和整理信息的研究员",
	//       Instruction: "你是一个信息研究员。使用 search 工具搜索用户需要的信息，整理后返回结果。请用中文回复。",
	//       Model:       cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{searchTool}},
	//       },
	//       MaxIterations: 3,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建研究 Agent")
	fmt.Println()

	// 4. 创建编码 Agent
	fmt.Println("【4】创建编码 Agent")
	// TODO: 创建专门负责编码的 Agent
	// 提示:
	//   codingAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name:        "coder",
	//       Description: "负责编写和执行代码的编程专家",
	//       Instruction: "你是一个Go编程专家。使用 run_code 工具执行代码。请用中文回复。",
	//       Model:       cm,
	//       ToolsConfig: adk.ToolsConfig{
	//           ToolsNodeConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{codeTool}},
	//       },
	//       MaxIterations: 3,
	//   })
	fmt.Println("  ⚠️  请完成 TODO: 创建编码 Agent")
	fmt.Println()

	// 5. 使用 SetSubAgents 创建主 Agent
	fmt.Println("【5】使用 SetSubAgents 创建主 Agent")
	// TODO: 先创建主 Agent，再用 SetSubAgents 绑定子 Agent
	// 提示:
	//   mainAgent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
	//       Name: "coordinator", Description: "协调员",
	//       Instruction: "研究问题转移到 researcher，编程问题转移到 coder。请用中文回复。",
	//       Model: cm, MaxIterations: 5,
	//   })
	//   mainAgentWithSubs, err := adk.SetSubAgents(ctx, mainAgent, []adk.Agent{researchAgent, codingAgent})
	fmt.Println("  ⚠️  请完成 TODO: 使用 SetSubAgents")
	fmt.Println()

	// 6. 运行多 Agent 系统
	fmt.Println("【6】运行多 Agent 系统")
	// TODO: 创建 Runner 并查询
	// 提示:
	//   runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: mainAgentWithSubs})
	//   iter := runner.Query(ctx, "帮我搜索Go语言并发编程的信息")
	fmt.Println("  ⚠️  请完成 TODO: 运行多 Agent 系统")
	fmt.Println()

	// 7. Agent-as-Tool 模式
	fmt.Println("【7】Agent-as-Tool 模式")
	fmt.Println("  除了 SetSubAgents 的控制转移模式，")
	fmt.Println("  还可以用 adk.NewAgentTool 将 Agent 封装为工具：")
	fmt.Println("    researchTool := adk.NewAgentTool(ctx, researchAgent)")
	fmt.Println()

	// 8. 两种模式对比
	fmt.Println("【8】两种多 Agent 模式对比")
	fmt.Println("  SetSubAgents: 控制转移，上下文自动管理")
	fmt.Println("  NewAgentTool: Agent 作为工具被调用")
	fmt.Println()

	fmt.Println("=== Day 16 完成！===")
	fmt.Println("验证标准: 子 Agent 创建成功, SetSubAgents 绑定成功, 事件数 > 0")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	_ = ctx
	_ = llm.DefaultConfig
	_ = compose.ToolsNodeConfig{}
	_ = schema.UserMessage
}
