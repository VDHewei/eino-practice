#!/bin/bash
set -e
echo "=== Day 09 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "达标" || { echo "❌ 循环未达到目标分数"; exit 1; }
echo "$OUTPUT" | grep -q "技术支持" || { echo "❌ 技术问题路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "通用支持" || { echo "❌ 一般问题路由失败"; exit 1; }
echo "$OUTPUT" | grep -q "升级处理" || { echo "❌ 升级处理未触发"; exit 1; }
echo "$OUTPUT" | grep -q "最终分数" || { echo "❌ 未显示最终结果"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 09 验证通过 ==="
