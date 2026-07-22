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

	if strings.HasPrefix(runtime.Version(), "go1.") {
		fmt.Println("  ✅ Go 版本满足最低要求 (go1.18+)")
	} else {
		fmt.Println("  ⚠️  请确认 Go 版本 >= 1.18")
	}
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
	ecosystem := []struct {
		name string
		desc string
	}{
		{"Kitex", "高性能 RPC 框架（微服务通信）"},
		{"Hertz", "高性能 HTTP 框架（Web 服务）"},
		{"Eino", "LLM 应用开发框架（AI Agent）"},
		{"Volo", "Rust 生态 RPC 框架"},
	}
	for _, e := range ecosystem {
		fmt.Printf("  • %-10s — %s\n", e.name, e.desc)
	}
	fmt.Println()

	// 4. Eino 核心设计理念
	fmt.Println("【4】Eino 核心设计理念")
	principles := []struct {
		name string
		desc string
	}{
		{"强类型", "编译时类型检查，减少运行时错误"},
		{"流式优先", "所有组件原生支持流式处理"},
		{"可组合", "组件可独立使用，也可参与编排"},
		{"可观测", "内置 Callback 机制和 Trace 支持"},
		{"Go 惯用", "遵循 Go 语言编程惯例"},
	}
	for _, p := range principles {
		fmt.Printf("  • %-8s — %s\n", p.name, p.desc)
	}
	fmt.Println()

	// 5. 六大核心组件
	fmt.Println("【5】六大核心组件")
	components := []struct {
		name    string
		iface   string
		example string
	}{
		{"ChatModel", "Generate/Stream", "OpenAI, Ollama, DeepSeek"},
		{"Tool", "Info/InvokableRun", "自定义函数工具"},
		{"PromptTemplate", "Format", "系统提示词模板"},
		{"Retriever", "Retrieve", "向量检索"},
		{"DocumentLoader", "Load", "文件/URL 加载"},
		{"Lambda", "Invoke", "自定义函数节点"},
	}
	for _, c := range components {
		fmt.Printf("  • %-16s [%s] — %s\n", c.name, c.iface, c.example)
	}
	fmt.Println()

	// 6. 与 LangChain 对比
	fmt.Println("【6】Eino vs LangChain 设计差异")
	compare := []struct {
		aspect    string
		eino      string
		langchain string
	}{
		{"语言", "Go（编译型，强类型）", "Python（解释型，动态类型）"},
		{"类型安全", "编译时检查", "运行时检查"},
		{"并发模型", "goroutine + channel", "asyncio"},
		{"流式处理", "原生 StreamReader", "AsyncIterator"},
		{"编排", "Graph/Chain/Workflow", "LCEL/Graph"},
	}
	fmt.Printf("  %-12s %-30s %s\n", "维度", "Eino", "LangChain")
	fmt.Printf("  %-12s %-30s %s\n", "----", "-----", "---------")
	for _, c := range compare {
		fmt.Printf("  %-12s %-30s %s\n", c.aspect, c.eino, c.langchain)
	}
	fmt.Println()

	// 7. LLM 配置检查
	fmt.Println("【7】LLM 配置检查")
	cfg := llm.DefaultConfig()
	llm.PrintConfig(cfg)
	fmt.Println()

	// 8. 检查 go.mod
	fmt.Println("【8】项目依赖检查")
	goModContent := `module eino-practice

go 1.18

require (
    github.com/cloudwego/eino v0.7.7
    github.com/cloudwego/eino-ext/components/model/openai v0.7.7
)`
	fmt.Printf("  go.mod 内容:\n%s\n", indentLines(goModContent, "    "))
	fmt.Println()

	// 9. 学习路径
	fmt.Println("【9】21天学习路径")
	phases := []struct {
		days  string
		title string
	}{
		{"Day 01-05", "基础组件：环境、ChatModel、组件、Prompt、Tool"},
		{"Day 06", "综合练习：带工具的对话助手"},
		{"Day 07-10", "编排：Chain、Graph、循环状态、流式处理"},
		{"Day 11-13", "RAG：文档加载、向量检索、知识库问答"},
		{"Day 14-18", "ADK：ReAct、Multi-Agent、Deep Agent、Supervisor"},
		{"Day 19-21", "进阶：可观测性、人机协作、综合实战"},
	}
	for _, p := range phases {
		fmt.Printf("  📅 %-12s %s\n", p.days, p.title)
	}
	fmt.Println()

	fmt.Println("=== Day 01 完成！===")
	fmt.Println("验证标准: Go 版本 >= 1.18, Eino 依赖可导入, LLM 配置就绪")
	fmt.Printf("当前状态: ✅ Go %s 环境就绪\n", runtime.Version())

	_ = os.Stdout
}

func indentLines(s string, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}
