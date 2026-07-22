package main

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ========== 复用组件 ==========

type FileLoader struct {
	Docs []*schema.Document
}

func (l *FileLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
	return l.Docs, nil
}

type SimpleTextSplitter struct {
	ChunkSize int
	Overlap   int
}

func (s *SimpleTextSplitter) Transform(ctx context.Context, docs []*schema.Document, opts ...document.TransformerOption) ([]*schema.Document, error) {
	var result []*schema.Document
	for _, doc := range docs {
		runes := []rune(doc.Content)
		start := 0
		chunkIdx := 0
		for start < len(runes) {
			end := start + s.ChunkSize
			if end > len(runes) {
				end = len(runes)
			}
			chunk := &schema.Document{
				ID:      fmt.Sprintf("%s_chunk_%d", doc.ID, chunkIdx),
				Content: string(runes[start:end]),
				MetaData: map[string]any{
					"source":    doc.MetaData["source"],
					"chunk_idx": chunkIdx,
				},
			}
			result = append(result, chunk)
			start = end - s.Overlap
			if start <= 0 || start >= end {
				start = end
			}
			chunkIdx++
		}
	}
	return result, nil
}

type MockEmbedder struct {
	Dim int
}

func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	results := make([][]float64, len(texts))
	for i, text := range texts {
		results[i] = e.textToVector(text)
	}
	return results, nil
}

func (e *MockEmbedder) textToVector(text string) []float64 {
	vec := make([]float64, e.Dim)
	runes := []rune(text)
	for i, r := range runes {
		vec[i%e.Dim] += float64(r)
	}
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}

type InMemoryVectorStore struct {
	docs []*schema.Document
	vecs [][]float64
}

func (s *InMemoryVectorStore) Store(docs []*schema.Document, vecs [][]float64) {
	s.docs = append(s.docs, docs...)
	s.vecs = append(s.vecs, vecs...)
}

func (s *InMemoryVectorStore) Search(queryVec []float64, topK int) []*schema.Document {
	type scored struct {
		doc   *schema.Document
		score float64
	}
	var results []scored
	for i, vec := range s.vecs {
		score := cosineSimilarity(queryVec, vec)
		results = append(results, scored{doc: s.docs[i], score: score})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })
	if topK > len(results) {
		topK = len(results)
	}
	out := make([]*schema.Document, topK)
	for i := 0; i < topK; i++ {
		results[i].doc.WithScore(results[i].score)
		out[i] = results[i].doc
	}
	return out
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

type VectorRetriever struct {
	embedder *MockEmbedder
	store    *InMemoryVectorStore
	topK     int
}

func (r *VectorRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
	vecs, err := r.embedder.EmbedStrings(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	return r.store.Search(vecs[0], r.topK), nil
}

// ========== 知识库文档 ==========
var knowledgeDocs = []*schema.Document{
	{ID: "eino_1", Content: "Eino 是 CloudWeGo 生态中的 AI 应用开发框架，使用 Go 语言编写。它提供了组件层、编排层和 ADK 层的三层架构。", MetaData: map[string]any{"source": "eino_intro.md"}},
	{ID: "eino_2", Content: "Eino 的核心设计理念包括：强类型保证（编译时类型检查）、流式优先（所有组件支持流式处理）、可观测性（内置 Callback 和 Trace 机制）。", MetaData: map[string]any{"source": "eino_design.md"}},
	{ID: "eino_3", Content: "Eino 的六大核心组件：ChatModel（对话模型）、Tool（工具）、PromptTemplate（提示模板）、Retriever（检索器）、Document Loader（文档加载器）、Lambda（自定义函数）。", MetaData: map[string]any{"source": "eino_components.md"}},
	{ID: "eino_4", Content: "Eino 的编排层提供 Chain 和 Graph 两种方式。Chain 是线性管道，Graph 是有向图，支持条件分支和循环边。Graph 通过 WithGenLocalState 支持共享状态。", MetaData: map[string]any{"source": "eino_compose.md"}},
	{ID: "eino_5", Content: "Eino 的 RAG 能力通过 Loader、Transformer、Embedder、Indexer、Retriever 五个组件协同工作。完整流程：加载文档 → 切分 → 向量化 → 存储 → 检索 → 生成。", MetaData: map[string]any{"source": "eino_rag.md"}},
	{ID: "eino_6", Content: "Eino ADK（Agent Development Kit）提供 ChatModelAgent、Runner 等高级抽象。ChatModelAgent 实现了 ReAct 模式，支持自动工具选择和多步推理。", MetaData: map[string]any{"source": "eino_adk.md"}},
	{ID: "eino_7", Content: "CloudWeGo 是字节跳动开源的微服务框架生态，包括 Kitex（RPC 框架）、Hertz（HTTP 框架）和 Eino（AI 框架）。三者可以独立使用，也可以协同工作。", MetaData: map[string]any{"source": "cloudwego.md"}},
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 13: 检索增强生成完整流程 ===")
	fmt.Println()

	cm, err := llm.NewChatModel(ctx)
	if err != nil {
		fmt.Printf("❌ 创建 ChatModel 失败: %v\n", err)
		return
	}

	// ========== 1. 构建知识库 ==========
	fmt.Println("【1】构建知识库")
	loader := &FileLoader{Docs: knowledgeDocs}
	docs, err := loader.Load(ctx, document.Source{URI: "knowledge_base"})
	if err != nil {
		fmt.Printf("  ❌ 加载失败: %v\n", err)
		return
	}

	splitter := &SimpleTextSplitter{ChunkSize: 100, Overlap: 20}
	chunks, err := splitter.Transform(ctx, docs)
	if err != nil {
		fmt.Printf("  ❌ 切分失败: %v\n", err)
		return
	}

	embedder := &MockEmbedder{Dim: 64}
	contents := make([]string, len(chunks))
	for i, c := range chunks {
		contents[i] = c.Content
	}
	vecs, err := embedder.EmbedStrings(ctx, contents)
	if err != nil {
		fmt.Printf("  ❌ 向量化失败: %v\n", err)
		return
	}

	store := &InMemoryVectorStore{}
	store.Store(chunks, vecs)
	fmt.Printf("  ✅ 知识库构建完成: %d 篇文档 → %d 个 chunk\n", len(docs), len(chunks))
	fmt.Println()

	// ========== 2. 创建检索器 ==========
	fmt.Println("【2】创建检索器")
	ret := &VectorRetriever{embedder: embedder, store: store, topK: 3}
	fmt.Println("  ✅ VectorRetriever 创建成功 (topK=3)")
	fmt.Println()

	// ========== 3. RAG 手动流程 ==========
	fmt.Println("【3】RAG 手动流程：检索 → 增强 → 生成")
	queries := []string{
		"Eino 有哪些核心组件？",
		"什么是 RAG？",
		"CloudWeGo 包含哪些项目？",
		"Eino 的设计理念是什么？",
		"Eino 的编排层有哪些方式？",
	}

	for i, query := range queries {
		fmt.Printf("  问题[%d]: %s\n", i+1, query)

		// 检索
		results, err := ret.Retrieve(ctx, query)
		if err != nil {
			fmt.Printf("    ❌ 检索失败: %v\n", err)
			continue
		}

		// 构建增强上下文
		var contextBuilder strings.Builder
		contextBuilder.WriteString("参考信息：\n")
		for j, doc := range results {
			contextBuilder.WriteString(fmt.Sprintf("[%d] %s\n", j+1, doc.Content))
		}

		// 生成
		messages := []*schema.Message{
			{Role: schema.System, Content: "基于以下参考信息回答用户问题。如果参考信息中没有相关内容，请说明。\n\n" + contextBuilder.String()},
			{Role: schema.User, Content: query},
		}

		resp, err := cm.Generate(ctx, messages)
		if err != nil {
			fmt.Printf("    ❌ 生成失败: %v\n", err)
			continue
		}
		fmt.Printf("    回答: %s\n", resp.Content)
	}
	fmt.Println()

	// ========== 4. RAG Chain 编排 ==========
	fmt.Println("【4】RAG Chain 编排")
	ragTmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage("基于以下参考信息回答用户问题。\n\n{context}"),
		schema.UserMessage("{question}"),
	)

	// 用 Chain 编排：Lambda(retrieve+augment) → Prompt → Model
	chain := compose.NewChain[map[string]any, *schema.Message]()
	chain.
		AppendLambda(compose.InvokableLambda(
			func(ctx context.Context, input map[string]any) (map[string]any, error) {
				query, _ := input["question"].(string)
				docs, err := ret.Retrieve(ctx, query)
				if err != nil {
					return nil, err
				}
				var sb strings.Builder
				for i, doc := range docs {
					sb.WriteString(fmt.Sprintf("[%d] %s\n", i+1, doc.Content))
				}
				input["context"] = sb.String()
				return input, nil
			},
		), compose.WithNodeName("retrieve_augment")).
		AppendChatTemplate(ragTmpl, compose.WithNodeName("prompt")).
		AppendChatModel(cm, compose.WithNodeName("model"))

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	out, err := r.Invoke(ctx, map[string]any{
		"question": "Eino 是什么？",
		"context":  "", // 将由 retrieve_augment 节点填充
	})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  [Chain RAG] 问题: Eino 是什么？\n")
	fmt.Printf("  [Chain RAG] 回答: %s\n", out.Content)
	fmt.Println()

	fmt.Println("=== Day 13 完成！===")
	fmt.Println("验证标准: 知识库构建成功, RAG 全链路输出正确")
	fmt.Println("当前状态: ✅ 检索增强生成完整流程完成")
}
