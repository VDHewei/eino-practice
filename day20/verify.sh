#!/bin/bash
set -e
echo "=== Day 20 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "send_email" || { echo "❌ 邮件工具未调用"; exit 1; }
echo "$OUTPUT" | grep -q "人工确认" || { echo "❌ 人工确认步骤缺失"; exit 1; }
echo "$OUTPUT" | grep -q "恢复执行" || { echo "❌ 恢复执行缺失"; exit 1; }
echo "$OUTPUT" | grep -q "邮件已发送" || { echo "❌ 邮件发送结果不正确"; exit 1; }
echo "$OUTPUT" | grep -q "Checkpoint" || { echo "❌ Checkpoint 说明缺失"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 20 验证通过 ==="
