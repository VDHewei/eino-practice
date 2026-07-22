#!/bin/bash
set -e
echo "=== Day 14 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "ChatModelAgent 创建成功" || { echo "❌ Agent 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "Runner 创建成功" || { echo "❌ Runner 创建失败"; exit 1; }
echo "$OUTPUT" | grep -q "get_weather" || { echo "❌ 工具调用未出现"; exit 1; }
echo "$OUTPUT" | grep -q "25°C" || { echo "❌ 最终回复不正确"; exit 1; }
echo "$OUTPUT" | grep -q "总事件数" || { echo "❌ 未显示事件数"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 14 验证通过 ==="
