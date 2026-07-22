#!/bin/bash
set -e
echo "=== Day 05 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "get_weather" || { echo "❌ WeatherTool 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "calculator" || { echo "❌ CalculatorTool 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "get_time" || { echo "❌ TimeTool 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q '"result": 15.00' || { echo "❌ 加法运算结果不正确"; exit 1; }
echo "$OUTPUT" | grep -q '"result": 5.00' || { echo "❌ 减法运算结果不正确"; exit 1; }
echo "$OUTPUT" | grep -q '"result": 28.00' || { echo "❌ 乘法运算结果不正确"; exit 1; }
echo "$OUTPUT" | grep -q '"result": 5.00' || { echo "❌ 除法运算结果不正确"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 05 验证通过 ==="
