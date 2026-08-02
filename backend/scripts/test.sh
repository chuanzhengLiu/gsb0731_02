#!/usr/bin/env bash
# 运行后端集成测试：在 golang:1.21 容器里跑，连到 compose 的 MySQL 的独立测试库。
# 前提：使用 docker compose 启动 MySQL（容器必须带有 com.docker.compose.* 标签）。
#
# 用法：
#   bash backend/scripts/test.sh                # 跑全部包
#   bash backend/scripts/test.sh ./internal/... # 跑指定包
set -euo pipefail

BACKEND_DIR="$(cd "$(dirname "$0")/.." && pwd)"
ROOT_DIR="$(cd "$BACKEND_DIR/.." && pwd)"
cd "$BACKEND_DIR"

# 复用 deploy/lib.sh 中的 trim / is_placeholder，避免规则散落多处。
# shellcheck source=../../deploy/lib.sh
. "$ROOT_DIR/deploy/lib.sh"

if [ -f "$ROOT_DIR/.env" ]; then
  set -a
  . "$ROOT_DIR/.env"
  set +a
fi

PKG="${1:-./...}"
COMPOSE_SERVICE="${COMPOSE_SERVICE:-mysql}"
MYSQL_CONTAINER_NAME="${MYSQL_CONTAINER_NAME:-succucare-mysql}"

# 测试会 DROP/CREATE DATABASE，必须使用有建库权限的账号。
# 业务账号默认只被授予业务库权限，所以这里默认使用 root / MYSQL_ROOT_PASSWORD。
TEST_DB_USER="${TEST_MYSQL_USER:-root}"
TEST_DB_PASSWORD="${TEST_MYSQL_PASSWORD:-${MYSQL_ROOT_PASSWORD:?请在 .env 中设置 MYSQL_ROOT_PASSWORD，或显式设置 TEST_MYSQL_PASSWORD}}"
TEST_DB_NAME="${TEST_MYSQL_DATABASE:-succucare_test}"
TEST_DB_HOST="${TEST_MYSQL_HOST:-mysql}"
TEST_DB_PORT="${TEST_MYSQL_PORT:-3306}"

# 只提示变量名，不回显值，避免密码进入终端历史或日志。
if is_placeholder "$TEST_DB_PASSWORD"; then
  echo "MYSQL_ROOT_PASSWORD / TEST_MYSQL_PASSWORD 为空或仍是模板占位值，请先在 .env 中改成真实密码。" >&2
  exit 1
fi

find_mysql_container() {
  local cid

  cid="$(docker ps -q \
    --filter "label=com.docker.compose.service=${COMPOSE_SERVICE}" \
    --filter "label=com.docker.compose.project.working_dir=${ROOT_DIR}" \
    | head -n 1 || true)"
  if [ -n "$cid" ]; then
    printf '%s\n' "$cid"
    return
  fi

  cid="$(docker ps -q \
    --filter "label=com.docker.compose.service=${COMPOSE_SERVICE}" \
    --filter "name=${MYSQL_CONTAINER_NAME}" \
    | head -n 1 || true)"
  if [ -n "$cid" ]; then
    if docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$cid" 2>/dev/null | grep -q .; then
      printf '%s\n' "$cid"
      return
    fi
  fi

  cid="$(docker ps -q --filter "name=/${MYSQL_CONTAINER_NAME}$" | head -n 1 || true)"
  if [ -n "$cid" ]; then
    if docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$cid" 2>/dev/null | grep -q .; then
      printf '%s\n' "$cid"
      return
    fi
  fi
}

MYSQL_CID="$(find_mysql_container)"
if [ -z "$MYSQL_CID" ]; then
  cat >&2 <<EOF
未找到由 docker compose 管理且正在运行的 mysql 容器。
请先在项目根目录运行：docker compose up -d mysql
如果 MySQL 是手工 docker run 启动的，本脚本无法可靠推断网络/缓存卷，
请改用 compose，或显式设置 COMPOSE_NETWORK / GO_CACHE_VOLUME / TEST_MYSQL_DSN。
EOF
  exit 1
fi

PROJECT="$(docker inspect -f '{{index .Config.Labels "com.docker.compose.project"}}' "$MYSQL_CID")"
PROJECT_CLEAN="$(printf '%s' "$PROJECT" | tr -cd '[:alnum:]_.-')"
if [ -z "$PROJECT_CLEAN" ]; then
  echo "mysql 容器缺少 com.docker.compose.project 标签，无法推断网络名和缓存卷名。" >&2
  exit 1
fi

# 容器可能挂多张网络（业务网 + 监控网），只选带有本 compose project 标签的那张，
# 而不是把所有网络名拼接到一起。
pick_compose_network() {
  local cid="$1" project="$2" net label
  while IFS= read -r net; do
    [ -z "$net" ] && continue
    label="$(docker network inspect -f '{{index .Labels "com.docker.compose.project"}}' "$net" 2>/dev/null || true)"
    if [ "$label" = "$project" ]; then
      printf '%s\n' "$net"
      return 0
    fi
  done < <(docker inspect -f '{{range $name, $conf := .NetworkSettings.Networks}}{{$name}}
{{end}}' "$cid")
  return 1
}

NETWORK="${COMPOSE_NETWORK:-$(pick_compose_network "$MYSQL_CID" "$PROJECT" || true)}"
if [ -z "$NETWORK" ]; then
  echo "无法从容器标签推断出 compose 业务网络，请显式设置 COMPOSE_NETWORK。" >&2
  exit 1
fi

CACHE_VOLUME="${GO_CACHE_VOLUME:-${PROJECT_CLEAN}_gocache}"
case "$CACHE_VOLUME" in
  [a-zA-Z0-9][a-zA-Z0-9_.-]*) ;;
  *)
    echo "非法的 Go 缓存卷名（必须以字母或数字开头），请通过 GO_CACHE_VOLUME 设置一个合法名称。" >&2
    exit 1
    ;;
esac

docker volume create "$CACHE_VOLUME" >/dev/null

# 不再在 shell 里手工拼 DSN：把用户名/密码/地址分段传给容器，
# 由 go-sql-driver/mysql 负责转义，密码里带 @ : / 等字符也不会解析错。
# 若显式设置了 TEST_MYSQL_DSN，则以它为准（需自行保证密码已正确转义）。
DOCKER_ARGS=(
  --rm
  --network "$NETWORK"
  -v "$BACKEND_DIR":/app
  -w /app
  -v "$CACHE_VOLUME":/go
  -e GOFLAGS=-mod=mod
  -e GOPROXY=https://goproxy.cn,direct
  -e TEST_MYSQL_HOST="$TEST_DB_HOST"
  -e TEST_MYSQL_PORT="$TEST_DB_PORT"
  -e TEST_MYSQL_USER="$TEST_DB_USER"
  -e TEST_MYSQL_PASSWORD="$TEST_DB_PASSWORD"
  -e TEST_MYSQL_DATABASE="$TEST_DB_NAME"
)
if [ -n "${TEST_MYSQL_DSN:-}" ]; then
  DOCKER_ARGS+=(-e "TEST_MYSQL_DSN=$TEST_MYSQL_DSN")
fi

exec docker run "${DOCKER_ARGS[@]}" golang:1.21 go test "$PKG" -cover
