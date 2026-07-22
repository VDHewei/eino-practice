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
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ========== 复用 Day 11/12 的组件 ==========

// FileLoader 实现 document.Loader 接口
type FileLoader struct {
	Docs []*schema.Document
}

func (l *FileLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
	return l.Docs, nil
}

// SimpleTextSplitter 实现 document.Transformer 接口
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

// MockEmbedder 实现 embedding.Embedder 接口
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

// InMemoryVectorStore 内存向量存储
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

// VectorRetriever 实现 retriever.Retriever 接口
// TODO: 实现 VectorRetriever
// 提示: 参照 Day 12 的实现
type VectorRetriever struct {
	embedder *MockEmbedder
	store    *InMemoryVectorStore
	topK     int
}

// TODO: 实现 Retrieve 方法
// func (r *VectorRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) { ... }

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

	// ========== 1. 构建知识库 ==========
	fmt.Println("【1】构建知识库")
	// TODO: 加载文档、切分、向量化、存储
	// 提示:
	//   loader := &FileLoader{Docs: knowledgeDocs}
	//   docs, _ := loader.Load(ctx, document.Source{URI: "knowledge_base"})
	//   splitter := &SimpleTextSplitter{ChunkSize: 100, Overlap: 20}
	//   chunks, _ := splitter.Transform(ctx, docs)
	//   embedder := &MockEmbedder{Dim: 64}
	//   contents := make([]string, len(chunks))
	//   for i, c := range chunks { contents[i] = c.Content }
	//   vecs, _ := embedder.EmbedStrings(ctx, contents)
	//   store := &InMemoryVectorStore{}
	//   store.Store(chunks, vecs)
	fmt.Println("  ⚠️  请完成 TODO: 构建知识库")
	fmt.Println()

	// ========== 2. 创建检索器 ==========
	fmt.Println("【2】创建检索器")
	// TODO: 创建 VectorRetriever
	// 提示:
	//   ret := &VectorRetriever{embedder: embedder, store: store, topK: 3}
	fmt.Println("  ⚠️  请完成 TODO: 创建检索器")
	fmt.Println()

	// ========== 3. RAG 手动流程 ==========
	fmt.Println("【3】RAG 手动流程：检索 → 增强 → 生成")
	// TODO: 手动执行 RAG 流程
	// 提示:
	//   cm, _ := llm.NewChatModel(ctx)
	//   query := "Eino 有哪些核心组件？"
	//   results, _ := ret.Retrieve(ctx, query)
	//   var contextBuilder strings.Builder
	//   for i, doc := range results {
	//       contextBuilder.WriteString(fmt.Sprintf("[%d] %s\n", i+1, doc.Content))
	//   }
	//   messages := []*schema.Message{
	//       {Role: schema.System, Content: "基于参考信息回答。\n\n" + contextBuilder.String()},
	//       {Role: schema.User, Content: query},
	//   }
	//   resp, _ := cm.Generate(ctx, messages)
	fmt.Println("  ⚠️  请完成 TODO: 手动执行 RAG 流程")
	fmt.Println()

	// ========== 4. RAG Graph 编排 ==========
	fmt.Println("【4】RAG Graph 编排")
	// TODO: 用 Graph 编排 RAG 管线
	// 提示:
	//   g := compose.NewGraph[string, *schema.Message]()
	//   g.AddRetrieverNode("retrieve", ret)
	//   g.AddLambdaNode("augment", compose.InvokableLambda(
	//       func(ctx context.Context, docs []*schema.Document) (map[string]any, error) {
	//           var sb strings.Builder
	//           for i, doc := range docs { sb.WriteString(fmt.Sprintf("[%d] %s\n", i+1, doc.Content)) }
	//           return map[string]any{"context": sb.String()}, nil
	//       },
	//   ))
	//   ragTmpl := prompt.FromMessages(schema.FString,
	//       schema.SystemMessage("基于以下参考信息回答用户问题。\n\n{context}"),
	//       schema.UserMessage("{question}"),
	//   )
	//   g.AddChatTemplateNode("prompt", ragTmpl)
	//   g.AddChatModelNode("model", cm)
	//   g.AddEdge(compose.START, "retrieve")
	//   g.AddEdge("retrieve", "augment")
	//   // augment 输出 map[string]any → prompt 需要 map[string]any
	//   // 需要添加 Lambda 将 query 也传入
	fmt.Println("  ⚠️  请完成 TODO: 用 Graph 编排 RAG")
	fmt.Println()

	fmt.Println("=== Day 13 完成！===")
	fmt.Println("验证标准: 知识库构建成功, RAG 全链路输出正确")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = prompt.FromMessages
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.Builder{}
	_ = cosineSimilarity
}
