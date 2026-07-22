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
type FileLoader struct {
	Content string
}

func (l *FileLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
	return []*schema.Document{
		{
			ID:       "doc_1",
			Content:  l.Content,
			MetaData: map[string]any{"source": src.URI},
		},
	}, nil
}

// ========== 自定义 TextSplitter ==========
type SimpleTextSplitter struct {
	ChunkSize int // 每个 chunk 的最大字数
	Overlap   int // 重叠字数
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
					"parent_id": doc.ID,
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

// 示例文档
const sampleDoc = `Eino 是 CloudWeGo 生态中的 AI 应用开发框架。它提供了从组件层到编排层的完整抽象，帮助开发者快速构建生产级 AI 应用。

Eino 的核心设计理念包括：强类型保证、流式优先、可观测性。与 Python 的 LangChain 相比，Eino 利用 Go 的类型系统在编译时捕获错误，而非运行时。

Eino 的组件体系涵盖六大核心组件：ChatModel、Tool、PromptTemplate、Retriever、Document Loader、Lambda。每个组件都有明确的接口定义，可以独立使用，也可以参与编排。

编排层提供了 Chain（线性链）和 Graph（有向图）两种编排方式。Chain 适合简单的线性流程，Graph 适合复杂的非线性工作流，包括条件分支和循环。`

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 11: RAG 基础 - 文档加载与切分 ===")
	fmt.Println()

	// ========== 1. 使用 TextParser 解析文本 ==========
	fmt.Println("【1】使用 TextParser 解析纯文本")
	p := parser.TextParser{}
	docs, err := p.Parse(ctx, strings.NewReader("Hello, Eino RAG!"))
	if err != nil {
		fmt.Printf("  ❌ 解析失败: %v\n", err)
		return
	}
	for _, doc := range docs {
		fmt.Printf("  解析结果: Content=%q, Source=%v\n", doc.Content, doc.MetaData[parser.MetaKeySource])
	}
	fmt.Println()

	// ========== 2. 自定义 FileLoader ==========
	fmt.Println("【2】自定义 FileLoader（实现 document.Loader 接口）")
	loader := &FileLoader{Content: sampleDoc}
	loadedDocs, err := loader.Load(ctx, document.Source{URI: "eino_intro.md"})
	if err != nil {
		fmt.Printf("  ❌ 加载失败: %v\n", err)
		return
	}
	for _, doc := range loadedDocs {
		fmt.Printf("  加载成功: ID=%s, 内容长度=%d字, Source=%v\n",
			doc.ID, len([]rune(doc.Content)), doc.MetaData["source"])
	}
	fmt.Println()

	// ========== 3. 自定义 TextSplitter ==========
	fmt.Println("【3】自定义 TextSplitter（实现 document.Transformer 接口）")
	splitter := &SimpleTextSplitter{ChunkSize: 80, Overlap: 10}
	chunks, err := splitter.Transform(ctx, loadedDocs)
	if err != nil {
		fmt.Printf("  ❌ 切分失败: %v\n", err)
		return
	}
	fmt.Printf("  切分结果: %d 个 chunk\n", len(chunks))
	for _, chunk := range chunks {
		content := chunk.Content
		if len([]rune(content)) > 40 {
			content = string([]rune(content)[:40]) + "..."
		}
		fmt.Printf("  chunk[%s]: %q (source=%v, idx=%v)\n",
			chunk.ID, content, chunk.MetaData["source"], chunk.MetaData["chunk_idx"])
	}
	fmt.Println()

	// ========== 4. 完整文档处理管线 ==========
	fmt.Println("【4】完整文档处理管线（Chain 方式）")
	chain := compose.NewChain[document.Source, []*schema.Document]()
	chain.AppendLoader(&FileLoader{Content: sampleDoc}, compose.WithNodeName("loader"))
	chain.AppendDocumentTransformer(&SimpleTextSplitter{ChunkSize: 100, Overlap: 20}, compose.WithNodeName("splitter"))

	r, err := chain.Compile(ctx)
	if err != nil {
		fmt.Printf("  ❌ 编译失败: %v\n", err)
		return
	}

	result, err := r.Invoke(ctx, document.Source{URI: "pipeline_test.md"})
	if err != nil {
		fmt.Printf("  ❌ 调用失败: %v\n", err)
		return
	}
	fmt.Printf("  管线输出: %d 个 chunk\n", len(result))
	for i, chunk := range result {
		content := chunk.Content
		if len([]rune(content)) > 30 {
			content = string([]rune(content)[:30]) + "..."
		}
		fmt.Printf("  chunk[%d]: %q\n", i, content)
	}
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
	fmt.Println("当前状态: ✅ RAG 基础 - 文档加载与切分完成")

	_ = llm.DefaultConfig
}
