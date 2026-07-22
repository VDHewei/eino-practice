#!/bin/bash
set -e
echo "=== Day 15 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "search" || { echo "❌ 搜索工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "calculator" || { echo "❌ 计算工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "goroutine" || { echo "❌ 最终回复不包含搜索结果"; exit 1; }
echo "$OUTPUT" | grep -q "32" || { echo "❌ 最终回复不包含计算结果"; exit 1; }
echo "$OUTPUT" | grep -q "最终回复" || { echo "❌ 未显示最终回复"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 15 验证通过 ==="
