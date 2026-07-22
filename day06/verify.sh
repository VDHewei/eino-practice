#!/bin/bash
set -e
echo "=== Day 06 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "get_weather" || { echo "❌ 天气工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "calculator" || { echo "❌ 计算工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "get_time" || { echo "❌ 时间工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "42.00" || { echo "❌ 计算结果不正确 (15+27=42)"; exit 1; }
echo "$OUTPUT" | grep -q "共 4 轮对话" || { echo "❌ 对话轮数不正确"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 06 验证通过 ==="
