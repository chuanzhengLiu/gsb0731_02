#!/usr/bin/env bash
# 一条命令跑后端集成测试（httptest 走完整 handler→service→repository→真实 MySQL）：
#   bash backend/scripts/test.sh                  # 起 MySQL（如未启动）-> 等就绪 -> 跑全部测试
#   bash backend/scripts/test.sh ./internal/...   # 只跑指定包
#   bash backend/scripts/test.sh --down           # 跑完顺带 docker compose down（保留数据卷）
#
# 从空环境开始只需要：cp .env.example .env 填好密钥，然后执行本脚本。
# 测试库 <MYSQL_DATABASE>_test 由测试基建自动重建（internal/handler/main_test.go），不影响业务库。
# 跑完默认保留 MySQL 运行（本地开发库也用它），想彻底收尾用 --down 或自行 docker compose down。
set -euo pipefail

cd "$(dirname "$0")/../.."   # 项目根目录

DOWN_AFTER=0
PKG="./..."
for arg in "$@"; do
  case "$arg" in
    --down) DOWN_AFTER=1 ;;
    *) PKG="$arg" ;;
  esac
done

if [ ! -f .env ]; then
  echo "错误：缺少根目录 .env（cp .env.example .env 后填写真实密钥）。" >&2
  exit 1
fi
set -a; . ./.env; set +a
DB_NAME="${MYSQL_DATABASE:-succucare}"

# 收尾：--down 时无论测试成败都停掉 compose 栈（保留数据卷）
cleanup() {
  if [ "$DOWN_AFTER" = "1" ]; then
    echo "== 收尾：docker compose down（保留数据卷）=="
    docker compose down || true
  fi
}
trap cleanup EXIT

echo "== 启动 MySQL（compose，已在跑则跳过）=="
docker compose up -d mysql

# 在 mysql 容器内执行客户端：容器环境自带 MYSQL_ROOT_PASSWORD（compose 从 .env 注入），
# 通过 MYSQL_PWD 传密，避免密码出现在进程参数里。
mysql_cli() {
  docker compose exec -T mysql sh -c \
    'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -uroot --default-character-set=utf8mb4 "$@"' sh "$@"
}

echo "== 等待 MySQL 就绪 =="
tries=0
until mysql_cli -e 'SELECT 1' >/dev/null 2>&1; do
  tries=$((tries + 1))
  if [ "$tries" -ge 60 ]; then
    echo "错误：等待 MySQL 就绪超时（约 120s），请查 docker compose logs mysql。" >&2
    exit 1
  fi
  sleep 2
done

# 测试容器与 mysql 同在 compose 网络，通过服务名 mysql:3306 访问；
# 网络名由 compose 顶层 name: succucare 固定为 succucare_default，可用 COMPOSE_NETWORK 覆盖。
NETWORK="${COMPOSE_NETWORK:-succucare_default}"
DSN="${TEST_MYSQL_DSN:-root:${MYSQL_ROOT_PASSWORD}@tcp(mysql:3306)/${DB_NAME}_test?parseTime=true&charset=utf8mb4}"

echo "== 运行集成测试：${PKG} =="
docker run --rm --network "$NETWORK" \
  -v "$PWD/backend":/app -w /app -v succucare-gocache:/go \
  -e GOFLAGS=-mod=mod -e GOPROXY=https://goproxy.cn,direct \
  -e TEST_MYSQL_DSN="$DSN" \
  golang:1.21 go test "$PKG" -cover

echo "== 完成。MySQL 仍在运行（docker compose down 可停止；或下次用 --down 自动收尾）=="
