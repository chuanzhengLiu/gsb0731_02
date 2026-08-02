#!/usr/bin/env bash
# 数据库初始化 / 重置入口。密码、库名等复用根目录 .env 的同一批 DB_* 变量，不写死。
#
# 背景：docker-entrypoint-initdb.d 里的脚本只在「数据卷为空」的首次启动执行；
# 数据卷已存在时不会重放，改了迁移或想清库都不生效。本脚本提供显式入口。
#
# 用法（在仓库任意位置均可）：
#   bash backend/scripts/db.sh init     # 幂等应用建表 + 种子（种子用 INSERT IGNORE，不翻倍）
#   bash backend/scripts/db.sh reset    # 危险：删库重建并重新灌入种子（清空业务数据，需确认）
#
# 前提：docker compose 的 mysql 服务已启动且健康。
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# shellcheck source=./env.sh
. "$SCRIPT_DIR/env.sh"

CMD="${1:-}"

DB_PASSWORD="$(dotenv_get DB_PASSWORD)"
: "${DB_PASSWORD:?请先在根目录 .env 设置 DB_PASSWORD（cp .env.example .env）}"
DB_NAME="$(dotenv_get DB_NAME succucare)"

SCHEMA="$REPO_ROOT/backend/migrations/001_schema.sql"
SEED="$REPO_ROOT/backend/migrations/002_seed.sql"
for f in "$SCHEMA" "$SEED"; do
  [ -f "$f" ] || { echo "找不到迁移脚本 $f" >&2; exit 1; }
done

# 确认 mysql 服务在运行
if [ -z "$(compose_cmd ps -q mysql 2>/dev/null)" ]; then
  echo "MySQL 服务未在运行，请先: docker compose up -d mysql" >&2
  exit 1
fi

# 在容器里执行 mysql 客户端。密码通过 MYSQL_PWD 环境变量传入（-e 传给 docker exec），
# 不拼进命令行字符串——密码含引号 / $ / 空格都安全。第一个参数是要连接/选择的库名（可空）。
run_sql() {
  local db="$1"; shift
  # -T 关闭 TTY 分配，便于从 stdin 喂 SQL 文件
  compose_cmd exec -T -e MYSQL_PWD="$DB_PASSWORD" mysql \
    mysql -uroot --default-character-set=utf8mb4 ${db:+--database="$db"} "$@"
}

apply_migrations() {
  echo "==> 建表（001_schema.sql）..."
  run_sql "$DB_NAME" < "$SCHEMA"
  echo "==> 灌种子（002_seed.sql，INSERT IGNORE 幂等）..."
  run_sql "$DB_NAME" < "$SEED"
}

case "$CMD" in
  init)
    echo "==> 对库 '$DB_NAME' 应用迁移（幂等，不清数据）..."
    # 库可能尚不存在（例如换了 DB_NAME），先确保存在再建表
    run_sql "" -e "CREATE DATABASE IF NOT EXISTS \`$DB_NAME\` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;"
    apply_migrations
    echo "==> 完成。"
    ;;
  reset)
    echo "!!! 即将删除并重建数据库 '$DB_NAME'，其中所有数据将丢失。"
    read -r -p "确认重置？输入 yes 继续：" ans
    [ "$ans" = "yes" ] || { echo "已取消。"; exit 0; }
    echo "==> 删库 '$DB_NAME' 并重建..."
    run_sql "" -e "DROP DATABASE IF EXISTS \`$DB_NAME\`; CREATE DATABASE \`$DB_NAME\` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;"
    apply_migrations
    echo "==> 重置完成。"
    ;;
  *)
    echo "用法: bash backend/scripts/db.sh {init|reset}" >&2
    exit 2
    ;;
esac
