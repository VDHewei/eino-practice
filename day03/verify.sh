#!/bin/bash
set -e
echo "=== Day 03 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "ChatModel.Generate" || { echo "❌ ChatModel 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "Tool.Info" || { echo "❌ Tool 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "PromptTemplate.Format" || { echo "❌ PromptTemplate 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "Retriever.Retrieve" || { echo "❌ Retriever 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "Embedder.EmbedStrings" || { echo "❌ Embedder 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "Indexer.Store" || { echo "❌ Indexer 验证失败"; exit 1; }
echo "$OUTPUT" | grep -q "InferTool 成功" || { echo "❌ InferTool 验证失败"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 03 验证通过 ==="
