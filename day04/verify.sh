#!/bin/bash
set -e
echo "=== Day 04 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "Go 语言专家" || { echo "❌ 基础模板变量注入失败"; exit 1; }
echo "$OUTPUT" | grep -q "总消息数: 6" || { echo "❌ 对话历史模板消息数不正确"; exit 1; }
echo "$OUTPUT" | grep -q "Few-shot" || { echo "❌ Few-shot 示例未显示"; exit 1; }
echo "$OUTPUT" | grep -q "代码审查助手" || { echo "❌ 代码审查模板未显示"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 04 验证通过 ==="
