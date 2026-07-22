package main

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/schema"
)

// ========== MockEmbedder：基于字符频率的模拟向量化 ==========
// TODO: 实现 embedding.Embedder 接口
// 提示:
// type MockEmbedder struct {
//     Dim int // 向量维度
// }
//
// func (e *MockEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
//     results := make([][]float64, len(texts))
//     for i, text := range texts {
//         results[i] = e.textToVector(text)
//     }
//     return results, nil
// }
//
// func (e *MockEmbedder) textToVector(text string) []float64 {
//     vec := make([]float64, e.Dim)
//     runes := []rune(text)
//     for i, r := range runes {
//         vec[i%e.Dim] += float64(r)
//     }
//     // 归一化
//     var norm float64
//     for _, v := range vec { norm += v * v }
//     norm = math.Sqrt(norm)
//     if norm > 0 {
//         for i := range vec { vec[i] /= norm }
//     }
//     return vec
// }

// ========== InMemoryVectorStore：内存向量存储 ==========
// TODO: 实现向量存储和检索
// 提示:
// type InMemoryVectorStore struct {
//     docs  []*schema.Document
//     vecs  [][]float64
// }
//
// func (s *InMemoryVectorStore) Store(docs []*schema.Document, vecs [][]float64) {
//     s.docs = append(s.docs, docs...)
//     s.vecs = append(s.vecs, vecs...)
// }
//
// func (s *InMemoryVectorStore) Search(queryVec []float64, topK int) []*schema.Document {
//     type scored struct {
//         doc   *schema.Document
//         score float64
//     }
//     var results []scored
//     for i, vec := range s.vecs {
//         score := cosineSimilarity(queryVec, vec)
//         results = append(results, scored{doc: s.docs[i], score: score})
//     }
//     sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })
//     if topK > len(results) { topK = len(results) }
//     for i := 0; i < topK; i++ {
//         results[i].doc.WithScore(results[i].score)
//     }
//     out := make([]*schema.Document, topK)
//     for i := range out { out[i] = results[i].doc }
//     return out
// }

// cosineSimilarity 计算两个向量的余弦相似度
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

// ========== VectorRetriever：组合 Embedder + VectorStore ==========
// TODO: 实现 retriever.Retriever 接口
// 提示:
// type VectorRetriever struct {
//     embedder *MockEmbedder
//     store    *InMemoryVectorStore
//     topK     int
// }
//
// func (r *VectorRetriever) Retrieve(ctx context.Context, query string, opts ...retriever.Option) ([]*schema.Document, error) {
//     vecs, err := r.embedder.EmbedStrings(ctx, []string{query})
//     if err != nil { return nil, err }
//     return r.store.Search(vecs[0], r.topK), nil
// }

// 示例文档
var sampleDocs = []*schema.Document{
	{ID: "doc_1", Content: "Eino 是 CloudWeGo 推出的 Go 语言 AI 应用开发框架。它提供强类型、流式优先的组件抽象。"},
	{ID: "doc_2", Content: "Eino 的编排层支持 Chain 和 Graph 两种方式。Chain 适合线性流程，Graph 适合复杂工作流。"},
	{ID: "doc_3", Content: "RAG 是检索增强生成的缩写。它通过先检索相关文档，再让 LLM 基于检索结果生成回答。"},
	{ID: "doc_4", Content: "Eino 的 Tool 组件允许 LLM 调用外部功能。Tool Calling 流程包括工具选择、参数提取和结果回传。"},
	{ID: "doc_5", Content: "CloudWeGo 是字节跳动开源的微服务框架生态，包括 Kitex、Hertz 和 Eino 等项目。"},
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 12: RAG 进阶 - 向量检索与问答 ===")
	fmt.Println()

	// ========== 1. 创建 Embedder 并向量化文档 ==========
	fmt.Println("【1】创建 MockEmbedder 并向量化文档")
	// TODO: 创建 MockEmbedder，向量化文档
	// 提示:
	//   embedder := &MockEmbedder{Dim: 64}
	//   contents := make([]string, len(sampleDocs))
	//   for i, doc := range sampleDocs { contents[i] = doc.Content }
	//   vecs, err := embedder.EmbedStrings(ctx, contents)
	fmt.Println("  ⚠️  请完成 TODO: 创建 Embedder 并向量化文档")
	fmt.Println()

	// ========== 2. 存储向量 ==========
	fmt.Println("【2】存储向量到 InMemoryVectorStore")
	// TODO: 创建 VectorStore 并存储
	// 提示:
	//   store := &InMemoryVectorStore{}
	//   store.Store(sampleDocs, vecs)
	//   fmt.Printf("  已存储 %d 篇文档\n", len(store.docs))
	fmt.Println("  ⚠️  请完成 TODO: 存储向量")
	fmt.Println()

	// ========== 3. 检索测试 ==========
	fmt.Println("【3】检索测试")
	// TODO: 使用 VectorRetriever 检索
	// 提示:
	//   ret := &VectorRetriever{embedder: embedder, store: store, topK: 3}
	//   results, err := ret.Retrieve(ctx, "Eino 是什么？")
	//   for _, doc := range results {
	//       fmt.Printf("  [相似度=%.4f] %s\n", doc.Score(), doc.Content)
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 测试向量检索")
	fmt.Println()

	// ========== 4. RAG 全链路 ==========
	fmt.Println("【4】RAG 全链路：检索 → 增强 → 生成")
	// TODO: 构建 RAG 全链路
	// 提示:
	//   cm, err := llm.NewChatModel(ctx)
	//   query := "Eino 是什么？"
	//   results, _ := ret.Retrieve(ctx, query)
	//   var contextBuilder strings.Builder
	//   for i, doc := range results {
	//       contextBuilder.WriteString(fmt.Sprintf("[%d] %s\n", i+1, doc.Content))
	//   }
	//   messages := []*schema.Message{
	//       {Role: schema.System, Content: "基于以下参考信息回答用户问题。\n\n" + contextBuilder.String()},
	//       {Role: schema.User, Content: query},
	//   }
	//   resp, _ := cm.Generate(ctx, messages)
	fmt.Println("  ⚠️  请完成 TODO: 构建 RAG 全链路")
	fmt.Println()

	fmt.Println("=== Day 12 完成！===")
	fmt.Println("验证标准: 文档向量化成功, 检索结果按相似度排序, RAG 全链路输出正确")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = cosineSimilarity
	_ = sort.Slice
	_ = strings.Builder{}
}
