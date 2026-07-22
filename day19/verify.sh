#!/bin/bash
set -e
echo "=== Day 19 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "LoggingCallbackHandler 已注册" || { echo "❌ Handler 注册失败"; exit 1; }
echo "$OUTPUT" | grep -q "回调事件" || { echo "❌ 回调日志未记录"; exit 1; }
echo "$OUTPUT" | grep -q "OnStart" || { echo "❌ 未记录 OnStart 事件"; exit 1; }
echo "$OUTPUT" | grep -q "OnEnd" || { echo "❌ 未记录 OnEnd 事件"; exit 1; }
echo "$OUTPUT" | grep -q "HandlerBuilder" || { echo "❌ HandlerBuilder 未演示"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 19 验证通过 ==="
