package main

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// Reuse mock components from Day 12
type MockEmbedder struct{}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	result := make([][]float64, len(texts))
	for i, text := range texts {
		result[i] = mockEmbed(text)
	}
	return result, nil
}

func mockEmbed(text string) []float64 {
	vec := make([]float64, 16)
	for _, ch := range strings.ToLower(text) {
		idx := int(ch) % 16
		vec[idx] += 1.0
	}
	var sum float64
	for _, v := range vec { sum += v * v }
	if sum > 0 {
		for i := range vec { vec[i] /= math.Sqrt(sum) }
	}
	return vec
}

type InMemoryStore struct {
	docs    []*schema.Document
	vectors [][]float64
}

func (s *InMemoryStore) Add(ctx context.Context, docs []*schema.Document, emb embedding.Embedder) {
	for _, doc := range docs {
		vecs, _ := emb.EmbedStrings(ctx, []string{doc.Content})
		s.docs = append(s.docs, doc)
		s.vectors = append(s.vectors, vecs[0])
	}
}

func (s *InMemoryStore) Search(qVec []float64, topK int) []*schema.Document {
	type scored struct { doc *schema.Document; score float64 }
	var results []scored
	for i, doc := range s.docs {
		score := cosineSim(qVec, s.vectors[i])
		results = append(results, scored{doc, score})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })
	if topK > len(results) { topK = len(results) }
	docs := make([]*schema.Document, topK)
	for i := 0; i < topK; i++ { docs[i] = results[i].doc }
	return docs
}

func cosineSim(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a { dot += a[i]*b[i]; na += a[i]*a[i]; nb += b[i]*b[i] }
	if na == 0 || nb == 0 { return 0 }
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var ctxContent, question string
	for _, msg := range input {
		if msg.Role == schema.System { ctxContent = msg.Content }
		if msg.Role == schema.User { question = msg.Content }
	}
	resp := fmt.Sprintf("基于知识库: Eino 是 %s 的框架，回答了「%s」", 
		func() string {
			if strings.Contains(ctxContent, "CloudWeGo") { return "CloudWeGo 开源" }
			return "未知"
		}(), question)
	return schema.AssistantMessage(resp, nil), nil
}
func (m *MockChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	resp, _ := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](0)
	go func() { defer sw.Close(); sw.Send(resp, nil) }()
	return sr, nil
}
func (m *MockChatModel) BindTools(tools []*schema.ToolInfo) error { return nil }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 13: 构建知识库问答系统 ===")
	fmt.Println()

	// 1. 构建知识库
	fmt.Println("【1】构建 Eino 知识库")
	knowledgeDocs := []*schema.Document{
		{ID: "k1", Content: "Eino 是 CloudWeGo 开源的 LLM 应用开发框架，使用 Go 语言编写。"},
		{ID: "k2", Content: "Eino 提供 Chain、Graph、Workflow 三种编排方式，支持编译时类型检查。"},
		{ID: "k3", Content: "Eino ADK 支持 ReAct、Multi-Agent、Deep Agent、Supervisor 等 Agent 模式。"},
		{ID: "k4", Content: "Eino 原生支持流式处理，通过 schema.Pipe 和 StreamReader 实现。"},
		{ID: "k5", Content: "Eino 的 Callback 机制支持自定义 Handler 和 Trace 集成。"},
		{ID: "k6", Content: "Eino 支持中断和恢复（Interrupt/Resume），实现人机协作。"},
		{ID: "k7", Content: "Eino 组件包括 ChatModel、Tool、PromptTemplate、Retriever、Embedding 等。"},
	}

	embedder := &MockEmbedder{}
	store := &InMemoryStore{}
	store.Add(ctx, knowledgeDocs, embedder)
	fmt.Printf("  ✅ 知识库构建完成: %d 篇文档\n", len(knowledgeDocs))
	fmt.Println()

	// 2. 用 Graph 构建 RAG 管线
	fmt.Println("【2】用 Graph 构建 RAG 管线")
	fmt.Println("  Graph 结构:")
	fmt.Println("  START → retrieve → augment → generate → END")
	fmt.Println()

	// 定义 RAG 模板
	ragTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`基于以下上下文回答问题。

上下文:
{context}`),
		schema.UserMessage("{question}"),
	)

	cm := &MockChatModel{}

	// 构建 Graph
	g := compose.NewGraph[map[string]any, *schema.Message]()

	// 检索节点
	_ = g.AddLambdaNode("retrieve", compose.InvokableLambda(func(ctx context.Context, input map[string]any) (map[string]any, error) {
		query, _ := input["question"].(string)
		queryVecs, _ := embedder.EmbedStrings(ctx, []string{query})
		docs := store.Search(queryVecs[0], 3)
		var sb strings.Builder
		for _, doc := range docs {
			sb.WriteString(doc.Content)
			sb.WriteString("\n")
		}
		input["context"] = sb.String()
		input["retrieved_docs"] = docs
		fmt.Printf("    [retrieve] 检索到 %d 篇文档\n", len(docs))
		return input, nil
	}), compose.WithNodeName("检索"))

	// 增强节点
	_ = g.AddLambdaNode("augment", compose.InvokableLambda(func(ctx context.Context, input map[string]any) ([]*schema.Message, error) {
		msgs, err := ragTemplate.Format(ctx, input)
		if err != nil {
			return nil, err
		}
		fmt.Printf("    [augment] 构造 %d 条消息\n", len(msgs))
		return msgs, nil
	}), compose.WithNodeName("增强"))

	// 生成节点
	_ = g.AddChatModelNode("generate", cm, compose.WithNodeName("生成"))

	_ = g.AddEdge(compose.START, "retrieve")
	_ = g.AddEdge("retrieve", "augment")
	_ = g.AddEdge("augment", "generate")
	_ = g.AddEdge("generate", compose.END)

	r, err := g.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ Graph 编译失败: %v\n", err)
		return
	}
	fmt.Println("  ✅ RAG Graph 编译成功")
	fmt.Println()

	// 3. 测试不同类型的问题
	fmt.Println("【3】测试知识库问答")
	testQuestions := []struct {
		category string
		question string
	}{
		{"基础概念", "Eino 是什么？"},
		{"编排方式", "Eino 支持哪些编排方式？"},
		{"Agent 模式", "Eino 的 Agent 有哪些模式？"},
		{"组件体系", "Eino 有哪些核心组件？"},
		{"高级特性", "Eino 支持中断和恢复吗？"},
	}

	for i, tq := range testQuestions {
		fmt.Printf("\n  ── 测试 %d: [%s] ──\n", i+1, tq.category)
		fmt.Printf("  ❓ 问题: %s\n", tq.question)

		out, err := r.Invoke(ctx, map[string]any{
			"question": tq.question,
			"context":  "",
		})
		if err != nil {
			fmt.Printf("  ❌ 调用失败: %v\n", err)
			continue
		}
		fmt.Printf("  💡 回答: %s\n", out.Content)
	}
	fmt.Println()

	// 4. RAG 系统架构总结
	fmt.Println("【4】知识库问答系统架构")
	fmt.Println("  ┌──────────────────────────────────────────┐")
	fmt.Println("  │           离线索引阶段                    │")
	fmt.Println("  │  文档 → 切分 → Embedding → 向量存储      │")
	fmt.Println("  └──────────────┬───────────────────────────┘")
	fmt.Println("                 │")
	fmt.Println("  ┌──────────────┴───────────────────────────┐")
	fmt.Println("  │           在线查询阶段                    │")
	fmt.Println("  │  问题 → Embedding → 检索 → 增强 → 生成   │")
	fmt.Println("  └──────────────────────────────────────────┘")
	fmt.Println()

	// 5. 质量评估
	fmt.Println("【5】答案质量评估维度")
	dimensions := []struct {
		name string
		desc string
	}{
		{"准确性", "回答是否基于检索到的上下文"},
		{"完整性", "是否覆盖了问题的所有方面"},
		{"相关性", "检索的文档是否与问题相关"},
		{"无幻觉", "是否避免了编造信息"},
		{"引用性", "是否能追溯到源文档"},
	}
	for _, d := range dimensions {
		fmt.Printf("  • %-8s — %s\n", d.name, d.desc)
	}
	fmt.Println()

	fmt.Println("=== Day 13 完成！===")
	fmt.Println("验证标准: 5个测试问题全部正确回答")
	fmt.Printf("当前状态: ✅ 知识库问答系统构建完成 (%d 篇文档, %d 个测试)\n", len(knowledgeDocs), len(testQuestions))
}
