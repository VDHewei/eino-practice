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
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
)

// ===== Mock Embedder =====
type MockEmbedder struct{}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	result := make([][]float64, len(texts))
	for i, text := range texts {
		result[i] = mockEmbed(text)
	}
	return result, nil
}

// mockEmbed 模拟文本向量化（基于字符频率的简单哈希）
func mockEmbed(text string) []float64 {
	vec := make([]float64, 16)
	for _, ch := range strings.ToLower(text) {
		idx := int(ch) % 16
		vec[idx] += 1.0
	}
	// 归一化
	var sum float64
	for _, v := range vec {
		sum += v * v
	}
	if sum > 0 {
		for i := range vec {
			vec[i] /= math.Sqrt(sum)
		}
	}
	return vec
}

// ===== InMemoryVectorStore =====
type InMemoryVectorStore struct {
	documents []*schema.Document
	vectors   [][]float64
}

func NewInMemoryVectorStore() *InMemoryVectorStore {
	return &InMemoryVectorStore{}
}

func (s *InMemoryVectorStore) AddDocuments(ctx context.Context, docs []*schema.Document, embedder embedding.Embedder) error {
	vectors, err := embedder.EmbedStrings(ctx, []string{joinContents(docs)})
	if err != nil {
		return err
	}
	// 为每个文档单独嵌入
	for _, doc := range docs {
		vec, err := embedder.EmbedStrings(ctx, []string{doc.Content})
		if err != nil {
			return err
		}
		s.documents = append(s.documents, doc)
		s.vectors = append(s.vectors, vec[0])
	}
	_ = vectors
	return nil
}

func (s *InMemoryVectorStore) Search(queryVec []float64, topK int) []*schema.Document {
	type scored struct {
		doc   *schema.Document
		score float64
	}
	var results []scored
	for i, doc := range s.documents {
		score := cosineSimilarity(queryVec, s.vectors[i])
		results = append(results, scored{doc: doc, score: score})
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})
	if topK > len(results) {
		topK = len(results)
	}
	docs := make([]*schema.Document, topK)
	for i := 0; i < topK; i++ {
		docs[i] = results[i].doc
	}
	return docs
}

func cosineSimilarity(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func joinContents(docs []*schema.Document) string {
	var sb strings.Builder
	for _, doc := range docs {
		sb.WriteString(doc.Content)
		sb.WriteString(" ")
	}
	return sb.String()
}

// ===== Mock Retriever =====
type VectorRetriever struct {
	store    *InMemoryVectorStore
	embedder embedding.Embedder
	topK     int
}

func (r *VectorRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	queryVecs, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	docs := r.store.Search(queryVecs[0], r.topK)
	return docs, nil
}

// ===== Mock ChatModel =====
type MockChatModel struct{}

func (m *MockChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	var context, question string
	for _, msg := range input {
		if msg.Role == schema.System {
			context = msg.Content
		}
		if msg.Role == schema.User {
			question = msg.Content
		}
	}
	return schema.AssistantMessage(fmt.Sprintf("[RAG 回复] 基于知识库回答「%s」: %s", question, context[:min(50, len(context))]), nil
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

	fmt.Println("=== Eino 学习课程 Day 12: RAG 进阶 - 向量检索与问答 ===")
	fmt.Println()

	// 1. 准备知识库文档
	fmt.Println("【1】准备知识库文档")
	knowledgeDocs := []*schema.Document{
		{ID: "doc1", Content: "Eino 是 CloudWeGo 开源的 LLM 应用开发框架，使用 Go 语言编写。"},
		{ID: "doc2", Content: "Eino 提供了 Chain、Graph、Workflow 三种编排方式。"},
		{ID: "doc3", Content: "Eino 的 ADK 支持 ReAct、Multi-Agent、Deep Agent 等 Agent 模式。"},
		{ID: "doc4", Content: "Eino 原生支持流式处理，所有组件都可以流式输入输出。"},
		{ID: "doc5", Content: "Eino 的 Callback 机制支持 Trace 和 OpenTelemetry 集成。"},
	}
	for _, doc := range knowledgeDocs {
		fmt.Printf("  📄 %s: %s\n", doc.ID, doc.Content)
	}
	fmt.Println()

	// 2. 向量化文档
	fmt.Println("【2】向量化文档（Mock Embedding）")
	embedder := &MockEmbedder{}
	store := NewInMemoryVectorStore()
	err := store.AddDocuments(ctx, knowledgeDocs, embedder)
	if err != nil {
		fmt.Printf("  ❌ 向量化失败: %v\n", err)
		return
	}
	fmt.Printf("  ✅ %d 篇文档已向量化并存储\n", len(knowledgeDocs))
	fmt.Printf("  向量维度: %d\n", len(store.vectors[0]))
	fmt.Println()

	// 3. 向量检索
	fmt.Println("【3】向量检索")
	retriever := &VectorRetriever{store: store, embedder: embedder, topK: 3}

	queries := []string{
		"Eino 是什么框架？",
		"Eino 支持哪些编排方式？",
		"Eino 的 Agent 有哪些模式？",
	}

	for _, query := range queries {
		fmt.Printf("\n  🔍 查询: %s\n", query)
		results, err := retriever.Retrieve(ctx, query)
		if err != nil {
			fmt.Printf("  ❌ 检索失败: %v\n", err)
			continue
		}
		for i, doc := range results {
			fmt.Printf("     结果 %d: [%s] %s\n", i+1, doc.ID, doc.Content)
		}
	}
	fmt.Println()

	// 4. RAG 全链路
	fmt.Println("【4】RAG 全链路: Question → Retrieve → Augment → Generate")
	fmt.Println()

	// RAG 模板
	ragTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`你是一个知识库问答助手。请基于以下检索到的上下文回答问题。

上下文:
{context}

要求：
1. 只基于上下文回答，不要编造
2. 如果上下文不足以回答，请说明`),
		schema.UserMessage("{question}"),
	)

	cm := &MockChatModel{}

	// 执行 RAG
	query := "Eino 是什么框架？"
	fmt.Printf("  用户问题: %s\n", query)

	// Step 1: Retrieve
	retrievedDocs, _ := retriever.Retrieve(ctx, query)
	fmt.Printf("  Step 1 检索: %d 篇文档\n", len(retrievedDocs))
	var contextBuilder strings.Builder
	for _, doc := range retrievedDocs {
		contextBuilder.WriteString(doc.Content)
		contextBuilder.WriteString("\n")
	}

	// Step 2: Augment
	msgs, _ := ragTemplate.Format(ctx, map[string]any{
		"context":   contextBuilder.String(),
		"question":  query,
	})
	fmt.Printf("  Step 2 增强: 构造 %d 条消息\n", len(msgs))

	// Step 3: Generate
	resp, _ := cm.Generate(ctx, msgs)
	fmt.Printf("  Step 3 生成: %s\n", resp.Content)
	fmt.Println()

	// 5. RAG 架构说明
	fmt.Println("【5】RAG 全链路架构")
	fmt.Println("  ┌─────────────────────────────────────────────┐")
	fmt.Println("  │              RAG 全链路                      │")
	fmt.Println("  │                                             │")
	fmt.Println("  │  用户问题                                    │")
	fmt.Println("  │    ↓                                        │")
	fmt.Println("  │  Embedder.EmbedStrings → 查询向量            │")
	fmt.Println("  │    ↓                                        │")
	fmt.Println("  │  VectorStore.Search → Top-K 文档             │")
	fmt.Println("  │    ↓                                        │")
	fmt.Println("  │  PromptTemplate.Format → 增强后的消息        │")
	fmt.Println("  │    ↓                                        │")
	fmt.Println("  │  ChatModel.Generate → 最终回答               │")
	fmt.Println("  │                                             │")
	fmt.Println("  │  离线索引阶段:                               │")
	fmt.Println("  │  文档 → 切分 → Embedding → 向量存储          │")
	fmt.Println("  └─────────────────────────────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 12 完成！===")
	fmt.Println("验证标准: 向量检索 + RAG 全链路输出正确")
	fmt.Println("当前状态: ✅ RAG 向量检索与问答完成")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
