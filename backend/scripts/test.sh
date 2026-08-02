#!/usr/bin/env bash
# 运行后端集成测试：在 golang:1.21 容器里跑，连到 compose 的 MySQL 的独立测试库 succucare_test。
# 前提：docker compose 已启动（mysql 服务健康）。
#
# 用法：
#   bash backend/scripts/test.sh                # 跑全部包
#   bash backend/scripts/test.sh ./internal/... # 跑指定包
#
# 数据库密码从项目根目录的 .env 文件读取（MYSQL_ROOT_PASSWORD），
# 也可通过环境变量 TEST_MYSQL_DSN 直接指定完整 DSN。
set -euo pipefail

cd "$(dirname "$0")/.."   # 进入 backend 目录

# 从项目根目录 .env 读取 MYSQL_ROOT_PASSWORD（如果存在）
ENV_FILE="../.env"
MYSQL_PASSWORD="${MYSQL_ROOT_PASSWORD:-}"
if [ -z "$MYSQL_PASSWORD" ] && [ -f "$ENV_FILE" ]; then
  MYSQL_PASSWORD=$(grep -E '^MYSQL_ROOT_PASSWORD=' "$ENV_FILE" | cut -d= -f2- || true)
fi
MYSQL_PASSWORD="${MYSQL_PASSWORD:-change-me}"

PKG="${1:-./...}"
NETWORK="${COMPOSE_NETWORK:-succucare_default}"
# 容器内通过服务名 mysql:3306 访问；测试会自动重建 succucare_test 库
DSN="${TEST_MYSQL_DSN:-root:${MYSQL_PASSWORD}@tcp(mysql:3306)/succucare_test?parseTime=true&charset=utf8mb4}"

exec docker run --rm --network "$NETWORK" \
  -v "$PWD":/app -w /app -v succucare-gocache:/go \
  -e GOFLAGS=-mod=mod -e GOPROXY=https://goproxy.cn,direct \
  -e TEST_MYSQL_DSN="$DSN" \
  golang:1.21 go test "$PKG" -cover
