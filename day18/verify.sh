#!/bin/bash
set -e
echo "=== Day 18 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "研究专家创建成功" || { echo "❌ 研究专家创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "数学专家创建成功" || { echo "❌ 数学专家创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "Supervisor 创建成功" || { echo "❌ Supervisor 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "search" || { echo "❌ 搜索工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "add" || { echo "❌ 加法工具未调用"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 18 验证通过 ==="
