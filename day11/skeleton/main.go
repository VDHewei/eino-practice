package main

import (
	"context"
	"fmt"
	"strings"

	"eino-practice/pkg/llm"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/document/parser"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

// ========== 自定义 FileLoader ==========
// TODO: 实现 document.Loader 接口
// 提示:
// type FileLoader struct {
//     Content string
// }
//
// func (l *FileLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
//     return []*schema.Document{
//         {
//             ID:       "doc_1",
//             Content:  l.Content,
//             MetaData: map[string]any{"source": src.URI},
//         },
//     }, nil
// }

// ========== 自定义 TextSplitter ==========
// TODO: 实现 document.Transformer 接口
// 提示:
// type SimpleTextSplitter struct {
//     ChunkSize  int // 每个 chunk 的最大字数
//     Overlap    int // 重叠字数
// }
//
// func (s *SimpleTextSplitter) Transform(ctx context.Context, docs []*schema.Document, opts ...document.TransformerOption) ([]*schema.Document, error) {
//     var result []*schema.Document
//     for i, doc := range docs {
//         runes := []rune(doc.Content)
//         start := 0
//         chunkIdx := 0
//         for start < len(runes) {
//             end := start + s.ChunkSize
//             if end > len(runes) { end = len(runes) }
//             chunk := &schema.Document{
//                 ID:      fmt.Sprintf("%s_chunk_%d", doc.ID, chunkIdx),
//                 Content: string(runes[start:end]),
//                 MetaData: map[string]any{
//                     "source":    doc.MetaData["source"],
//                     "chunk_idx": chunkIdx,
//                     "parent_id": doc.ID,
//                 },
//             }
//             result = append(result, chunk)
//             start = end - s.Overlap
//             if start < 0 { start = 0 }
//             chunkIdx++
//         }
//         _ = i
//     }
//     return result, nil
// }

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 11: RAG 基础 - 文档加载与切分 ===")
	fmt.Println()

	// ========== 1. 使用 TextParser 解析文本 ==========
	fmt.Println("【1】使用 TextParser 解析纯文本")
	// TODO: 使用 parser.TextParser 解析文本
	// 提示:
	//   p := parser.TextParser{}
	//   docs, err := p.Parse(ctx, strings.NewReader("Hello, Eino RAG!"))
	//   fmt.Printf("  解析结果: ID=%s, Content=%s\n", docs[0].ID, docs[0].Content)
	fmt.Println("  ⚠️  请完成 TODO: 使用 TextParser 解析文本")
	fmt.Println()

	// ========== 2. 自定义 FileLoader ==========
	fmt.Println("【2】自定义 FileLoader（实现 document.Loader 接口）")
	// TODO: 创建 FileLoader 并加载文档
	// 提示:
	//   loader := &FileLoader{Content: "Go 是一门静态类型语言..."}
	//   docs, err := loader.Load(ctx, document.Source{URI: "test.md"})
	fmt.Println("  ⚠️  请完成 TODO: 创建并使用 FileLoader")
	fmt.Println()

	// ========== 3. 自定义 TextSplitter ==========
	fmt.Println("【3】自定义 TextSplitter（实现 document.Transformer 接口）")
	// TODO: 创建 SimpleTextSplitter 并切分文档
	// 提示:
	//   splitter := &SimpleTextSplitter{ChunkSize: 50, Overlap: 10}
	//   chunks, err := splitter.Transform(ctx, docs)
	//   for _, chunk := range chunks {
	//       fmt.Printf("  chunk[%s]: %q (source=%v)\n", chunk.ID, chunk.Content, chunk.MetaData["source"])
	//   }
	fmt.Println("  ⚠️  请完成 TODO: 创建并使用 TextSplitter")
	fmt.Println()

	// ========== 4. 完整文档处理管线 ==========
	fmt.Println("【4】完整文档处理管线（Chain 方式）")
	// TODO: 使用 Chain 编排 Loader → Splitter
	// 提示:
	//   chain := compose.NewChain[document.Source, []*schema.Document]()
	//   chain.AppendLoader(&FileLoader{Content: "..."})
	//   chain.AppendDocumentTransformer(&SimpleTextSplitter{ChunkSize: 50, Overlap: 10})
	//   r, err := chain.Compile(ctx)
	//   result, err := r.Invoke(ctx, document.Source{URI: "test.md"})
	fmt.Println("  ⚠️  请完成 TODO: 构建 Chain 文档处理管线")
	fmt.Println()

	// ========== 5. 切分策略对比 ==========
	fmt.Println("【5】切分策略对比")
	fmt.Println("  ┌────────────────┬────────────────────┬──────────────────────┐")
	fmt.Println("  │ 策略            │ 适用场景            │ 特点                  │")
	fmt.Println("  ├────────────────┼────────────────────┼──────────────────────┤")
	fmt.Println("  │ 按字数切分      │ 通用场景            │ 简单可靠，chunk 大小均匀│")
	fmt.Println("  │ 按段落切分      │ 结构化文档          │ 保留语义完整性        │")
	fmt.Println("  │ 按语义切分      │ 高质量 RAG          │ 需 Embedding，成本高  │")
	fmt.Println("  └────────────────┴────────────────────┴──────────────────────┘")
	fmt.Println()

	fmt.Println("=== Day 11 完成！===")
	fmt.Println("验证标准: 文档加载成功, 切分输出多个 chunk, 元数据正确")
	fmt.Println("当前状态: ⚠️  请完成 TODO 后验证")

	// 保留导入以避免编译错误
	_ = ctx
	_ = llm.DefaultConfig
	_ = document.Source{}
	_ = parser.TextParser{}
	_ = compose.WithNodeName
	_ = schema.FString
	_ = strings.NewReader
}
