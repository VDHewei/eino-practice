#!/bin/bash
set -e
echo "=== Day 11 验证 ==="

go build -o /dev/null . 2>&1
echo "✅ 编译通过"

OUTPUT=$(go run . 2>&1)
echo "$OUTPUT" | grep -q "文档加载" || { echo "❌ 文档加载失败"; exit 1; }
echo "$OUTPUT" | grep -q "TextParser 解析成功" || { echo "❌ TextParser 失败"; exit 1; }
echo "$OUTPUT" | grep -q "Chunk" || { echo "❌ 文档切分失败"; exit 1; }
echo "$OUTPUT" | grep -q "chunk_index" || { echo "❌ chunk 元数据缺失"; exit 1; }
echo "$OUTPUT" | grep -q "切分为" || { echo "❌ 未显示切分结果"; exit 1; }
echo "✅ 运行验证通过"

echo "=== Day 11 验证通过 ==="
