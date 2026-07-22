#!/bin/bash
set -e
echo "=== Day 17 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Deep Agent 创建成功\|降级为 ChatModelAgent" || { echo "❌ Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "search" || { echo "❌ 搜索工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "Eino" || { echo "❌ 报告不包含 Eino"; exit 1; }
echo "$OUTPUT" | grep -q "调研报告" || { echo "❌ 未生成报告"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 17 验证通过 ==="
