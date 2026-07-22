package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/components/document/parser"
	"github.com/cloudwego/eino/schema"
)

// SimpleTextSplitter 按字数切分文档
type SimpleTextSplitter struct {
	ChunkSize    int
	ChunkOverlap int
}

func NewSimpleTextSplitter(chunkSize, chunkOverlap int) *SimpleTextSplitter {
	return &SimpleTextSplitter{ChunkSize: chunkSize, ChunkOverlap: chunkOverlap}
}

func (s *SimpleTextSplitter) Transform(ctx context.Context, docs []*schema.Document, opts ...document.TransformerOption) ([]*schema.Document, error) {
	var result []*schema.Document
	for _, doc := range docs {
		content := doc.Content
		if len(content) <= s.ChunkSize {
			result = append(result, doc)
			continue
		}

		// 按字数切分（带重叠）
		start := 0
		chunkIdx := 0
		for start < len(content) {
			end := start + s.ChunkSize
			if end > len(content) {
				end = len(content)
			}

			chunk := &schema.Document{
				ID:      fmt.Sprintf("%s_chunk_%d", doc.ID, chunkIdx),
				Content: content[start:end],
				MetaData: map[string]any{
					"source":      doc.MetaData["source"],
					"chunk_index": chunkIdx,
					"start":       start,
					"end":         end,
				},
			}
			result = append(result, chunk)

			start = end - s.ChunkOverlap
			if start <= 0 {
				start = end
			}
			chunkIdx++
		}
	}
	return result, nil
}

// MockFileLoader 模拟文件加载器
type MockFileLoader struct{}

func (l *MockFileLoader) Load(ctx context.Context, src document.Source, opts ...document.LoaderOption) ([]*schema.Document, error) {
	// 模拟从文件加载内容
	content := `# Eino 框架介绍

Eino 是 CloudWeGo 开源的 LLM 应用开发框架，使用 Go 语言编写。它的名字发音类似 "I know"，寓意"我知道"。

## 核心特性

Eino 提供了以下核心特性：
1. 组件抽象：ChatModel、Tool、PromptTemplate、Retriever 等可复用组件
2. 编排框架：Chain、Graph、Workflow 三种编排方式
3. 流式处理：原生支持流式输入输出
4. 类型安全：编译时类型检查，减少运行时错误
5. 可观测性：内置 Callback 机制和 Trace 支持

## 架构分层

Eino 采用分层架构设计：
- 组件层：提供基础组件抽象和实现
- 编排层：负责组件的组合和编排
- ADK 层：Agent 开发工具包
- DevOps 层：可视化和调试工具`

	return []*schema.Document{
		{
			ID:       "eino_intro",
			Content:  content,
			MetaData: map[string]any{"source": src.URI, "type": "markdown"},
		},
	}, nil
}

func main() {
	ctx := context.Background()

	fmt.Println("=== Eino 学习课程 Day 11: RAG 基础 - 文档加载与切分 ===")
	fmt.Println()

	// 1. 文档加载
	fmt.Println("【1】文档加载")
	loader := &MockFileLoader{}
	docs, err := loader.Load(ctx, document.Source{URI: "file:///eino_intro.md"})
	if err != nil {
		fmt.Printf("  ❌ 加载失败: %v\n", err)
		return
	}

	for i, doc := range docs {
		fmt.Printf("  📄 文档 %d:\n", i+1)
		fmt.Printf("     ID: %s\n", doc.ID)
		fmt.Printf("     来源: %s\n", doc.MetaData["source"])
		fmt.Printf("     内容长度: %d 字符\n", len(doc.Content))
		fmt.Printf("     前100字: %s...\n", doc.Content[:min(100, len(doc.Content))])
	}
	fmt.Println()

	// 2. 使用 TextParser 解析文本
	fmt.Println("【2】使用 parser.TextParser 解析文本")
	textParser := parser.TextParser{}
	parsedDocs, err := textParser.Parse(ctx, strings.NewReader("这是通过 TextParser 解析的文本内容。"))
	if err != nil {
		fmt.Printf("  ❌ 解析失败: %v\n", err)
		return
	}
	for _, doc := range parsedDocs {
		fmt.Printf("  ✅ 解析成功: %s\n", doc.Content)
		fmt.Printf("     元数据: source=%v\n", doc.MetaData[parser.MetaKeySource])
	}
	fmt.Println()

	// 3. 文档切分
	fmt.Println("【3】文档切分 — 按字数切分")
	splitter := NewSimpleTextSplitter(100, 20)
	chunks, err := splitter.Transform(ctx, docs)
	if err != nil {
		fmt.Printf("  ❌ 切分失败: %v\n", err)
		return
	}

	fmt.Printf("  原始文档: 1 个, %d 字符\n", len(docs[0].Content))
	fmt.Printf("  切分参数: chunkSize=100, overlap=20\n")
	fmt.Printf("  切分结果: %d 个 chunk\n\n", len(chunks))

	for i, chunk := range chunks {
		fmt.Printf("  📦 Chunk %d:\n", i)
		fmt.Printf("     ID: %s\n", chunk.ID)
		fmt.Printf("     长度: %d 字符\n", len(chunk.Content))
		fmt.Printf("     内容: %s...\n", chunk.Content[:min(60, len(chunk.Content))])
		if idx, ok := chunk.MetaData["chunk_index"]; ok {
			fmt.Printf("     元数据: chunk_index=%v, start=%v, end=%v\n",
				idx, chunk.MetaData["start"], chunk.MetaData["end"])
		}
		fmt.Println()
	}

	// 4. 切分策略对比
	fmt.Println("【4】切分策略对比")
	strategies := []struct {
		name     string
		desc     string
		useCase  string
	}{
		{"按字数切分", "固定长度 + 重叠", "通用场景，简单可靠"},
		{"按段落切分", "以空行为分隔", "结构化文档，保持语义"},
		{"按句子切分", "以句号为分隔", "需要完整语义的场景"},
		{"递归切分", "依次尝试多种分隔符", "复杂文档，最优语义保持"},
		{"语义切分", "基于 Embedding 相似度", "高质量 RAG，计算成本高"},
	}
	for _, s := range strategies {
		fmt.Printf("  • %-12s — %s (%s)\n", s.name, s.desc, s.useCase)
	}
	fmt.Println()

	// 5. 文档处理管线
	fmt.Println("【5】文档处理管线")
	fmt.Println("  文件/URL")
	fmt.Println("    ↓")
	fmt.Println("  DocumentLoader.Load() → []*schema.Document")
	fmt.Println("    ↓")
	fmt.Println("  TextParser.Parse() → 解析内容")
	fmt.Println("    ↓")
	fmt.Println("  TextSplitter.Transform() → 切分为 chunk")
	fmt.Println("    ↓")
	fmt.Println("  （Day 12: Embedding → 向量化 → 存储）")
	fmt.Println()

	// 6. 自定义 Loader 概念
	fmt.Println("【6】自定义 Loader 实现")
	fmt.Println("  实现 document.Loader 接口:")
	fmt.Println("  type Loader interface {")
	fmt.Println("      Load(ctx, src Source, opts...) ([]*Document, error)")
	fmt.Println("  }")
	fmt.Println()
	fmt.Println("  实际应用中可从以下源加载:")
	fmt.Println("  • 本地文件（File Loader）")
	fmt.Println("  • URL 网页（Web Loader）")
	fmt.Println("  • 数据库（DB Loader）")
	fmt.Println("  • PDF/Word（需对应 Parser）")
	fmt.Println()

	fmt.Println("=== Day 11 完成！===")
	fmt.Printf("验证标准: 文档加载 + 切分输出正确 chunk 数量\n")
	fmt.Printf("当前状态: ✅ RAG 文档处理完成 (加载 1 篇 → 切分为 %d 个 chunk)\n", len(chunks))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
