#!/usr/bin/env bash
# 一键初始化 / 重置 compose 中的业务数据库（库名取自 .env 的 MYSQL_DATABASE）。
#
# 背景：MySQL 容器仅在数据卷为空的首次启动时才执行 /docker-entrypoint-initdb.d 里的脚本，
# 数据卷一旦存在，migrations/ 中新增或修改的脚本都不会再自动重放。本脚本用于：
#   - 服务器上已有旧数据，需要重建库并应用全部 migrations/
#   - 本地想清空业务数据、回到初始状态
#
# 用法：
#   bash scripts/db-reset.sh          # 交互确认后重置
#   bash scripts/db-reset.sh --yes    # 跳过确认（部署 / CI 用）
#
# 前提：docker compose 已启动（mysql 服务在跑），根目录 .env 已配置。
# 密码不落盘、不出现在命令行：直接复用 mysql 容器内由 .env 注入的 MYSQL_ROOT_PASSWORD。
set -euo pipefail

cd "$(dirname "$0")/.."   # 项目根目录

if [ ! -f .env ]; then
  echo "错误：缺少根目录 .env（cp .env.example .env 后填写真实密钥）。" >&2
  exit 1
fi
set -a; . ./.env; set +a
DB_NAME="${MYSQL_DATABASE:-succucare}"

if [ "${1:-}" != "--yes" ] && [ "${1:-}" != "-y" ]; then
  read -r -p "将删除 ${DB_NAME} 库的全部数据并按 migrations/ 重建，继续？[y/N] " ans
  case "$ans" in
    y|Y|yes|YES) ;;
    *) echo "已取消。"; exit 1 ;;
  esac
fi

# 在 mysql 容器内执行客户端：容器环境自带 MYSQL_ROOT_PASSWORD（compose 从 .env 注入），
# 通过 MYSQL_PWD 传密，避免密码出现在进程参数里。
mysql_cli() {
  docker compose exec -T mysql sh -c \
    'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -uroot --default-character-set=utf8mb4 "$@"' sh "$@"
}

echo "等待 mysql 就绪..."
tries=0
until mysql_cli -e 'SELECT 1' >/dev/null 2>&1; do
  tries=$((tries + 1))
  if [ "$tries" -ge 60 ]; then
    echo "错误：等待 mysql 就绪超时（约 120s）。栈没起来？先 docker compose up -d，或查 docker compose logs mysql。" >&2
    exit 1
  fi
  sleep 2
done

echo "重建数据库 ${DB_NAME}..."
mysql_cli -e "DROP DATABASE IF EXISTS \`${DB_NAME}\`; CREATE DATABASE \`${DB_NAME}\` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;"

for f in backend/migrations/*.sql; do
  echo "应用迁移：$f"
  mysql_cli "$DB_NAME" < "$f"
done

echo "完成：${DB_NAME} 已按 backend/migrations/ 全量重建。"
