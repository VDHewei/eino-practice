#!/bin/bash
set -e
echo "=== Day 01 验证 ==="

# 编译检查
go build -o /dev/null . 2>&1
echo "✅ 编译通过"

# 运行检查
OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Go 版本" || { echo "❌ 未找到 Go 版本信息"; exit 1; }
echo "$OUTPUT" | grep -q "环境就绪" || { echo "❌ 未找到环境就绪信息"; exit 1; }
echo "$OUTPUT" | grep -q "ChatModel" || { echo "❌ 未找到组件列表"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 01 验证通过 ==="
