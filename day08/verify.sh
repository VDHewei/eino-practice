#!/bin/bash
set -e
echo "=== Day 08 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Graph Model" || { echo "❌ 线性图输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "长文本处理" || { echo "❌ 长文本分支路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "短文本处理" || { echo "❌ 短文本分支路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "并行图编译成功" || { echo "❌ 并行图编译失败"; exit 1; }
echo "$OUTPUT" | grep -q "→.*Graph Model.*←" || { echo "❌ Graph 重实现 Chain 失败"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 08 验证通过 ==="
