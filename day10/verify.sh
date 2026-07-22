#!/bin/bash
set -e
echo "=== Day 10 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "完整回复" || { echo "❌ Invoke 输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "流式回复" || { echo "❌ Stream 输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "chunk" || { echo "❌ 未显示 chunk 数量"; exit 1; }
echo "$OUTPUT" | grep -q "Chain Stream" || { echo "❌ Chain Stream 失败"; exit 1; }
echo "$OUTPUT" | grep -q "收集结果" || { echo "❌ Collect 失败"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 10 验证通过 ==="
