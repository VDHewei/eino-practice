package main

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"eino-practice/pkg/llm"
)

func main() {
	fmt.Println("=== Eino 学习课程 Day 01: 环境搭建与全景概览 ===")
	fmt.Println()

	// 1. 检查 Go 版本
	fmt.Println("【1】Go 环境检查")
	fmt.Printf("  Go 版本: %s\n", runtime.Version())
	fmt.Printf("  GOOS: %s, GOARCH: %s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("  GOROOT: %s\n", runtime.GOROOT())
	fmt.Printf("  NumCPU: %d\n", runtime.NumCPU())

	// TODO: 检查 Go 版本是否 >= 1.18，输出检查结果
	// 提示: 可以用 strings.HasPrefix(runtime.Version(), "go1.") 判断
	_ = strings.HasPrefix
	fmt.Println("  ⚠️  请自行完成版本检查 (TODO)")
	fmt.Println()

	// 2. Eino 框架架构概览
	fmt.Println("【2】Eino 框架架构概览")
	fmt.Println("  ┌─────────────────────────────────────────┐")
	fmt.Println("  │           DevOps 工具层                  │")
	fmt.Println("  │    (可视化调试 / 在线 Trace / 评估)       │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │           ADK 层 (Agent Dev Kit)         │")
	fmt.Println("  │  ChatModelAgent / DeepAgent / Supervisor  │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │           编排层 (Compose)               │")
	fmt.Println("  │    Chain / Graph / Workflow               │")
	fmt.Println("  ├─────────────────────────────────────────┤")
	fmt.Println("  │           组件层 (Components)            │")
	fmt.Println("  │  ChatModel / Tool / Prompt / Retriever    │")
	fmt.Println("  └─────────────────────────────────────────┘")
	fmt.Println()

	// 3. CloudWeGo 生态
	fmt.Println("【3】CloudWeGo 生态定位")
	// TODO: 定义并打印 CloudWeGo 生态项目列表
	// 提示: Kitex (RPC), Hertz (HTTP), Eino (AI Agent), Volo (Rust)
	fmt.Println("  • Kitex      — 高性能 RPC 框架（微服务通信）")
	fmt.Println("  • Hertz      — 高性能 HTTP 框架（Web 服务）")
	fmt.Println("  • Eino       — LLM 应用开发框架（AI Agent）")
	fmt.Println("  • Volo       — Rust 生态 RPC 框架")
	fmt.Println()

	// 4. Eino 核心设计理念
	fmt.Println("【4】Eino 核心设计理念")
	fmt.Println("  • 强类型   — 编译时类型检查，减少运行时错误")
	fmt.Println("  • 流式优先 — 所有组件原生支持流式处理")
	fmt.Println("  • 可组合   — 组件可独立使用，也可参与编排")
	fmt.Println("  • 可观测   — 内置 Callback 机制和 Trace 支持")
	fmt.Println("  • Go 惯用  — 遵循 Go 语言编程惯例")
	fmt.Println()

	// 5. 六大核心组件
	fmt.Println("【5】六大核心组件")
	// TODO: 定义并打印六大核心组件列表
	// 提示: ChatModel, Tool, PromptTemplate, Retriever, DocumentLoader, Lambda
	fmt.Println("  • ChatModel       [Generate/Stream] — OpenAI, Ollama, DeepSeek")
	fmt.Println("  • Tool            [Info/InvokableRun] — 自定义函数工具")
	fmt.Println("  • PromptTemplate  [Format] — 系统提示词模板")
	fmt.Println("  • Retriever       [Retrieve] — 向量检索")
	fmt.Println("  • DocumentLoader  [Load] — 文件/URL 加载")
	fmt.Println("  • Lambda          [Invoke] — 自定义函数节点")
	fmt.Println()

	// 6. LLM 配置检查
	fmt.Println("【6】LLM 配置检查")
	// TODO: 读取 LLM 配置并打印，使用 llm.DefaultConfig()
	// 提示: cfg := llm.DefaultConfig(); llm.PrintConfig(cfg)
	cfg := llm.DefaultConfig()
	llm.PrintConfig(cfg)
	fmt.Println()

	// 7. 学习路径
	fmt.Println("【7】21天学习路径")
	fmt.Println("  📅 Day 01-05   基础组件：环境、ChatModel、组件、Prompt、Tool")
	fmt.Println("  📅 Day 06      综合练习：带工具的对话助手")
	fmt.Println("  📅 Day 07-10   编排：Chain、Graph、循环状态、流式处理")
	fmt.Println("  📅 Day 11-13   RAG：文档加载、向量检索、知识库问答")
	fmt.Println("  📅 Day 14-18   ADK：ReAct、Multi-Agent、Deep Agent、Supervisor")
	fmt.Println("  📅 Day 19-21   进阶：可观测性、人机协作、综合实战")
	fmt.Println()

	fmt.Println("=== Day 01 完成！===")
	fmt.Println("验证标准: Go 版本 >= 1.18, Eino 依赖可导入, LLM 配置就绪")
	fmt.Printf("当前状态: ✅ Go %s 环境就绪\n", runtime.Version())

	_ = os.Stdout
}
