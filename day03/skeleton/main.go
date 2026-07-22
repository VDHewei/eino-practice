package main

import (
	"context"
	"fmt"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ===== Mock Tool =====
type MockTool struct{}

func (t *MockTool) Info(_ context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "mock_tool",
		Desc: "A mock tool for demonstration",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"input": {Type: schema.String, Desc: "input text", Required: true},
		}),
	}, nil
}
func (t *MockTool) InvokableRun(_ context.Context, argumentsInJSON string, _ ...tool.Option) (string, error) {
	return fmt.Sprintf(`{"result": "processed: %s"}`, argumentsInJSON), nil
}

// ===== Mock Retriever =====
type MockRetriever struct{}

func (r *MockRetriever) Retrieve(ctx context.Context, query string, opts ...interface{}) ([]*schema.Document, error) {
	return []*schema.Document{
		{ID: "doc1", Content: "Mock document for query: " + query},
	}, nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 03: 组件体系全览 ===")
	fmt.Println()

	// 1. 六大核心组件
	fmt.Println("【1】六大核心组件及其接口")
	fmt.Println()
	components := []struct {
		name    string
		iface   string
		methods string
	}{
		{"ChatModel", "model.ToolCallingChatModel", "Generate / Stream / BindTools"},
		{"Tool", "tool.InvokableTool", "Info / InvokableRun"},
		{"PromptTemplate", "prompt.ChatTemplate", "Format"},
		{"Retriever", "retriever.Retriever", "Retrieve"},
		{"DocumentLoader", "document.Loader", "Load"},
		{"Embedder", "embedding.Embedder", "EmbedStrings"},
	}
	for _, c := range components {
		fmt.Printf("  📦 %-16s\n", c.name)
		fmt.Printf("     接口: %s\n", c.iface)
		fmt.Printf("     方法: %s\n\n", c.methods)
	}

	// 2. 验证 ChatModel（真实 LLM）
	fmt.Println("【2】验证 ChatModel（真实 LLM）")
	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("  ❌ 创建 ChatModel 失败: %v\n", err)
		return
	}
	// TODO: 调用 cm.Generate 发送一条消息，打印回复
	// 提示: resp, err := cm.Generate(ctx, []*schema.Message{schema.UserMessage("用一句话介绍自己")})
	//        fmt.Printf("  回复: %s\n", resp.Content)
	_ = cm
	fmt.Println("  ⚠️  请完成 TODO: 调用 cm.Generate 并打印回复")
	fmt.Println()

	// 3. 验证 Tool
	fmt.Println("【3】验证 Tool (Mock)")
	tl := &MockTool{}
	info, _ := tl.Info(ctx)
	result, _ := tl.InvokableRun(ctx, `{"input":"test"}`)
	fmt.Printf("  ✅ Tool.Info → name=%s\n", info.Name)
	fmt.Printf("  ✅ Tool.InvokableRun → %s\n", result)
	fmt.Println()

	// 4. 验证 PromptTemplate
	fmt.Println("【4】验证 PromptTemplate")
	// TODO: 使用 prompt.FromMessages 创建模板并调用 Format
	// 提示:
	//   import "github.com/cloudwego/eino/components/prompt"
	//   tmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("You are a {role}."),
	//       schema.UserMessage("{question}"),
	//   )
	//   msgs, err := tmpl.Format(ctx, map[string]any{"role": "teacher", "question": "What is Go?"})
	//   然后把 msgs 传给 cm.Generate
	fmt.Println("  ⚠️  请完成 TODO: 创建 PromptTemplate 并调用 Format")
	fmt.Println()

	// 5. 验证 Retriever (Mock)
	fmt.Println("【5】验证 Retriever (Mock)")
	rt := &MockRetriever{}
	docs, _ := rt.Retrieve(ctx, "What is Eino?")
	fmt.Printf("  ✅ Retriever.Retrieve → %d docs\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("     doc[%d]: %s\n", i, doc.Content)
	}
	fmt.Println()

	// 6. utils.InferTool 演示
	fmt.Println("【6】utils.InferTool 自动推断工具 schema")
	type SearchParams struct {
		Query string `json:"query" jsonschema_description:"搜索关键词"`
	}
	searchFunc := func(ctx context.Context, params *SearchParams) (string, error) {
		return fmt.Sprintf("search result for: %s", params.Query), nil
	}
	inferredTool, err := utils.InferTool("search", "Search the web", searchFunc)
	if err != nil {
		fmt.Printf("  ❌ InferTool 失败: %v\n", err)
	} else {
		inferredInfo, _ := inferredTool.Info(ctx)
		fmt.Printf("  ✅ InferTool 成功: name=%s, desc=%s\n", inferredInfo.Name, inferredInfo.Desc)
	}
	fmt.Println()

	// 7. 组件流转说明
	fmt.Println("【7】schema.Message 在组件间流转")
	fmt.Println("  用户输入 → PromptTemplate.Format → []*schema.Message")
	fmt.Println("           → ChatModel.Generate → *schema.Message")
	fmt.Println("           → Tool.InvokableRun → string")
	fmt.Println("           → 回传为 ToolMessage → ChatModel 再次调用")
	fmt.Println()

	fmt.Println("=== Day 03 完成！===")
	fmt.Println("验证标准: 6大组件接口理解 + ChatModel + Tool + PromptTemplate 验证通过")
}
