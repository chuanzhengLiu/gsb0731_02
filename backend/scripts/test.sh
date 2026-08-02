#!/usr/bin/env bash
# 运行后端集成测试：在 golang:1.21 容器里跑，连到 compose 的 MySQL 的独立测试库。
# 一条命令搞定：自动拉起 mysql、等健康、再跑测试。不依赖写死的网络名 / 容器名。
#
# 用法：
#   bash backend/scripts/test.sh                # 起环境并跑全部包
#   bash backend/scripts/test.sh ./internal/... # 跑指定包
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR/.."   # 进入 backend 目录

# 只按需取变量，不整体 source .env（值含 & () 等特殊字符时 source 会在 set -e 下直接挂）
# shellcheck source=./env.sh
. "$SCRIPT_DIR/env.sh"

DB_PASSWORD="$(dotenv_get DB_PASSWORD)"
: "${DB_PASSWORD:?请先在根目录 .env 设置 DB_PASSWORD（cp .env.example .env）}"
DB_USER="$(dotenv_get DB_USER root)"
DB_NAME="$(dotenv_get DB_NAME succucare)"
# 测试库从业务库名派生，跟业务库隔离；测试代码会自动重建它。
TEST_DB="${TEST_DB_NAME:-${DB_NAME}_test}"

PKG="${1:-./...}"

# 1) 确保 mysql 起来且健康（一条命令就能把环境备好）
echo "==> 确保 MySQL 服务就绪..."
compose_cmd up -d mysql >/dev/null
cid="$(compose_cmd ps -q mysql)"
[ -n "$cid" ] || { echo "无法启动 mysql 服务" >&2; exit 1; }
for i in $(seq 1 40); do
  status="$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$cid" 2>/dev/null || echo none)"
  [ "$status" = "healthy" ] && break
  [ "$status" = "none" ] && break   # 没有 healthcheck 就不等
  printf '\r    等待 mysql 健康... (%s) %d/40' "$status" "$i"
  sleep 3
done
echo

# 2) 从实际环境拿网络名（而不是写死 succucare_default）
NETWORK="${COMPOSE_NETWORK:-$(compose_network || true)}"
: "${NETWORK:?无法确定 mysql 所在的 docker 网络，请检查 compose 是否已启动}"

# 3) 组装测试 DSN：容器内用服务名 mysql:3306，密码复用 DB_PASSWORD，库名由 DB_NAME 派生
DSN="${TEST_MYSQL_DSN:-${DB_USER}:${DB_PASSWORD}@tcp(mysql:3306)/${TEST_DB}?parseTime=true&charset=utf8mb4}"

echo "==> 在网络 '$NETWORK' 上跑测试（测试库 ${TEST_DB}）..."
exec docker run --rm --network "$NETWORK" \
  -v "$PWD":/app -w /app -v succucare-gocache:/go \
  -e GOFLAGS=-mod=mod -e GOPROXY=https://goproxy.cn,direct \
  -e TEST_MYSQL_DSN="$DSN" \
  golang:1.21 go test "$PKG" -cover
