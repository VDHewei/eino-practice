#!/bin/bash
# 验证所有模块的编译和运行
set -e

PROJECT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$PROJECT_DIR"

echo "=========================================="
echo "  Eino Practice - 全模块验证报告"
echo "=========================================="
echo ""

# 确保 go.mod 依赖已下载
echo "[0/21] 下载依赖..."
GOPROXY=https://goproxy.cn go mod download 2>/dev/null
echo ""

PASS=0
FAIL=0
SKIP=0

for i in $(seq -w 1 21); do
  DAY="day$i"
  echo "[$i/21] 验证 $DAY..."
  
  if [ ! -d "$DAY" ]; then
    echo "  ⏭️  跳过：目录不存在"
    SKIP=$((SKIP + 1))
    continue
  fi
  
  if [ -f "$DAY/verify.sh" ]; then
    cd "$DAY"
    if bash verify.sh > /tmp/verify_$DAY.log 2>&1; then
      echo "  ✅ 通过"
      PASS=$((PASS + 1))
    else
      echo "  ❌ 失败（查看 /tmp/verify_$DAY.log）"
      cat /tmp/verify_$DAY.log | tail -5
      FAIL=$((FAIL + 1))
    fi
    cd "$PROJECT_DIR"
  else
    # 没有 verify.sh，只检查编译
    if go build "./$DAY/" 2>/dev/null; then
      echo "  ✅ 编译通过"
      PASS=$((PASS + 1))
    else
      echo "  ❌ 编译失败"
      FAIL=$((FAIL + 1))
    fi
  fi
  echo ""
done

echo "=========================================="
echo "  验证结果: ✅ $PASS 通过 / ❌ $FAIL 失败 / ⏭️  $SKIP 跳过"
echo "=========================================="

if [ $FAIL -gt 0 ]; then
  exit 1
fi
