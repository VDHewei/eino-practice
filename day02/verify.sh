#!/bin/bash
set -e
echo "=== Day 02 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Mock LLM 回复" || { echo "❌ Generate 输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "流式回复" || { echo "❌ Stream 输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "chunk" || { echo "❌ 未显示 chunk 计数"; exit 1; }
echo "$OUTPUT" | grep -q "Token" || { echo "❌ 未显示 Token 统计"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 02 验证通过 ==="
