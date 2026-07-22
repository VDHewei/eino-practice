#!/bin/bash
set -e
echo "=== Day 07 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Chain 输出" || { echo "❌ 简单 Chain 输出不正确"; exit 1; }
echo "$OUTPUT" | grep -q "【处理后】" || { echo "❌ Lambda 后处理失败"; exit 1; }
echo "$OUTPUT" | grep -q "English path" || { echo "❌ 英文分支路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "中文路径" || { echo "❌ 中文分支路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "CHAIN 输出" || { echo "❌ 摘要链输出格式不正确"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 07 验证通过 ==="
