#!/bin/bash
set -e
echo "=== Day 13 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "知识库构建完成" || { echo "❌ 知识库构建失败"; exit 1; }
echo "$OUTPUT" | grep -q "RAG Graph 编译成功" || { echo "❌ Graph 编译失败"; exit 1; }
echo "$OUTPUT" | grep -q "CloudWeGo" || { echo "❌ 回答不包含正确信息"; exit 1; }
echo "$OUTPUT" | grep -q "retrieve" || { echo "❌ 检索节点未执行"; exit 1; }
echo "$OUTPUT" | grep -q "augment" || { echo "❌ 增强节点未执行"; exit 1; }
echo "$OUTPUT" | grep -c "测试" | grep -q "5" || { echo "❌ 测试数量不正确"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 13 验证通过 ==="
