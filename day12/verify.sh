#!/bin/bash
set -e
echo "=== Day 12 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "已向量化并存储" || { echo "❌ 向量化失败"; exit 1; }
echo "$OUTPUT" | grep -q "向量维度" || { echo "❌ 未显示向量维度"; exit 1; }
echo "$OUTPUT" | grep -q "向量检索" || { echo "❌ 检索失败"; exit 1; }
echo "$OUTPUT" | grep -q "RAG 回复" || { echo "❌ RAG 生成失败"; exit 1; }
echo "$OUTPUT" | grep -q "Step 3 生成" || { echo "❌ RAG 全链路不完整"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 12 验证通过 ==="
