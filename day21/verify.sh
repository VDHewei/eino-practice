#!/bin/bash
set -e
echo "=== Day 21 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Agent 创建成功" || { echo "❌ Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "search" || { echo "❌ 搜索工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "calculator" || { echo "❌ 计算工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "30.00" || { echo "❌ 计算结果不正确"; exit 1; }
echo "$OUTPUT" | grep -q "分析报告" || { echo "❌ 最终报告未生成"; exit 1; }
echo "$OUTPUT" | grep -q "Trace" || { echo "❌ Trace 日志缺失"; exit 1; }
echo "$OUTPUT" | grep -q "Chain 编译成功" || { echo "❌ Chain 编译失败"; exit 1; }
echo "$OUTPUT" | grep -q "21 天" || { echo "❌ 学习总结缺失"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 21 验证通过 ==="
