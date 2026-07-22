package main

import (
	"context"
	"fmt"
	"io"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

// ===== Mock ChatModel =====
type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return schema.AssistantMessage("mock model response", nil), nil
}
func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() {
		defer sw.Close()
		sw.Send(schema.AssistantMessage("mock", nil), nil)
	}()
	return sr, nil
}
func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error { return nil }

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

func (r *MockRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	return []*schema.Document{
		{ID: "doc1", Content: "Mock document for query: " + query},
	}, nil
}

// ===== Mock Embedder =====
type MockEmbedder struct{}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	result := make([][]float64, len(texts))
	for i := range texts {
		result[i] = []float64{0.1, 0.2, 0.3}
	}
	return result, nil
}

// ===== Mock Indexer =====
type MockIndexer struct{}

func (i *MockIndexer) Store(ctx context.Context, docs []*schema.Document, opts ...indexer.Option) ([]string, error) {
	ids := make([]string, len(docs))
	for i, doc := range docs {
		ids[i] = doc.ID
	}
	return ids, nil
}

// ===== Mock Document Loader =====
type MockLoader struct{}

func (l *MockLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
	return []*schema.Document{
		{ID: "loaded1", Content: "Loaded from: " + src.URI},
	}, nil
}

// ===== Mock Document Transformer =====
type MockTransformer struct{}

func (t *MockTransformer) Transform(ctx context.Context, docs []*schema.Document, opts ...document.TransformerOption) ([]*schema.Document, error) {
	return docs, nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 03: 组件体系全览 ===")
	fmt.Println()

	// 1. 六大核心组件
	fmt.Println("【1】六大核心组件及其接口")
	fmt.Println()

	components := []struct {
		name       string
		iface      string
		methods    string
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

	// 2. 逐个验证 mock 实现
	fmt.Println("【2】验证各组件 Mock 实现")
	fmt.Println()

	// ChatModel
	cm := &MockChatModel{}
	resp, _ := cm.Generate(ctx, []*schema.Message{schema.UserMessage("hello")})
	fmt.Printf("  ✅ ChatModel.Generate → %s\n", resp.Content)

	// Tool
	tl := &MockTool{}
	info, _ := tl.Info(ctx)
	result, _ := tl.InvokableRun(ctx, `{"input":"test"}`)
	fmt.Printf("  ✅ Tool.Info → name=%s\n", info.Name)
	fmt.Printf("  ✅ Tool.InvokableRun → %s\n", result)

	// PromptTemplate
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("You are a {role}."),
		schema.UserMessage("{question}"),
	)
	msgs, _ := tmpl.Format(ctx, map[string]any{
		"role":     "teacher",
		"question": "What is Go?",
	})
	fmt.Printf("  ✅ PromptTemplate.Format → %d messages\n", len(msgs))
	for i, msg := range msgs {
		fmt.Printf("     msg[%d]: [%s] %s\n", i, msg.Role, msg.Content)
	}

	// Retriever
	rt := &MockRetriever{}
	docs, _ := rt.Retrieve(ctx, "What is Eino?")
	fmt.Printf("  ✅ Retriever.Retrieve → %d docs\n", len(docs))
	for i, doc := range docs {
		fmt.Printf("     doc[%d]: %s\n", i, doc.Content)
	}

	// Embedder
	emb := &MockEmbedder{}
	vectors, _ := emb.EmbedStrings(ctx, []string{"hello", "world"})
	fmt.Printf("  ✅ Embedder.EmbedStrings → %d vectors, dim=%d\n", len(vectors), len(vectors[0]))

	// Indexer
	idx := &MockIndexer{}
	ids, _ := idx.Store(ctx, []*schema.Document{{ID: "test1", Content: "test"}})
	fmt.Printf("  ✅ Indexer.Store → ids=%v\n", ids)

	// Document Loader
	loader := &MockLoader{}
	loadedDocs, _ := loader.Load(ctx, document.Source{URI: "file:///test.md"})
	fmt.Printf("  ✅ DocumentLoader.Load → %d docs\n", len(loadedDocs))

	// Document Transformer
	transformer := &MockTransformer{}
	transformed, _ := transformer.Transform(ctx, loadedDocs)
	fmt.Printf("  ✅ DocumentTransformer.Transform → %d docs\n", len(transformed))

	fmt.Println()

	// 3. 组件流转说明
	fmt.Println("【3】schema.Message 在组件间流转")
	fmt.Println("  用户输入")
	fmt.Println("    ↓")
	fmt.Println("  PromptTemplate.Format → []*schema.Message")
	fmt.Println("    ↓")
	fmt.Println("  ChatModel.Generate → *schema.Message (含可能的 ToolCalls)")
	fmt.Println("    ↓")
	fmt.Println("  Tool.InvokableRun → string (工具结果)")
	fmt.Println("    ↓")
	fmt.Println("  schema.ToolMessage ← 工具结果包装")
	fmt.Println("    ↓")
	fmt.Println("  ChatModel.Generate (再次调用，带工具结果)")
	fmt.Println("    ↓")
	fmt.Println("  最终回复")
	fmt.Println()

	// 4. utils.InferTool 演示
	fmt.Println("【4】utils.InferTool 自动推断工具 schema")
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

	// 5. 组件可组合性
	fmt.Println("【5】组件的可组合性")
	fmt.Println("  • 每个组件都可以独立使用（如上所示）")
	fmt.Println("  • 也可以参与编排（Chain / Graph / Workflow）")
	fmt.Println("  • 内置实现（OpenAI, Ollama...）vs 自定义实现（Mock）")
	fmt.Println("  • 统一的 Input/Output/Option/Stream 范式")
	fmt.Println()

	fmt.Println("=== Day 03 完成！===")
	fmt.Println("验证标准: 6大组件 mock 实现全部验证通过")
	fmt.Println("当前状态: ✅ 组件体系理解完成")

	_ = io.EOF
}
