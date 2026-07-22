#!/bin/bash
set -e
echo "=== Day 16 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "研究 Agent 创建成功" || { echo "❌ 研究 Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "编码 Agent 创建成功" || { echo "❌ 编码 Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "主 Agent 创建成功" || { echo "❌ 主 Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "research" || { echo "❌ 工具调用未出现"; exit 1; }
echo "$OUTPUT" | grep -q "Multi-Agent 编排完成" || { echo "❌ 未完成"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 16 验证通过 ==="
