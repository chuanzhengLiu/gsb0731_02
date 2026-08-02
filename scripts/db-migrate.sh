#!/usr/bin/env bash
# 数据库迁移脚本：增量执行未跑过的迁移脚本，或全量重置数据库。
#
# 默认（增量模式）：通过 schema_migrations 表记录已执行的脚本，只补跑新增的 .sql，不丢数据。
# --reset：DROP DATABASE 后重放全部迁移（危险，需确认）。
#
# 用法：
#   bash scripts/db-migrate.sh            # 增量迁移
#   bash scripts/db-migrate.sh --reset    # 全量重置（有确认）
#   bash scripts/db-migrate.sh --reset --force   # 全量重置（跳过确认，CI 用）
#
# .env 解析规则与 docker compose 对齐：
#   - 支持单/双引号、# 注释、export 前缀
#   - 展开 $VAR / ${VAR}（从宿主环境），$$ 为字面 $
#   - 不执行命令替换（$(...)、反引号均按字面量处理）
set -euo pipefail

cd "$(dirname "$0")/.."

MIGRATIONS_DIR="./backend/migrations"

# ---------- 安全的 .env 解析 ----------

# 对值进行 $VAR / ${VAR} 展开，行为对齐 docker compose：
#   $$       -> $
#   $VAR     -> 环境变量 VAR 的值（未设置则为空）
#   ${VAR}   -> 同上
#   $(...)   -> 字面量（不执行命令）
#   其他字符  -> 原样保留
expand_vars() {
  local input="$1"
  local result="" i=0 ch next varname
  while [ "$i" -lt "${#input}" ]; do
    ch="${input:$i:1}"
    if [ "$ch" = '$' ] && [ "$((i+1))" -lt "${#input}" ]; then
      next="${input:$((i+1)):1}"
      if [ "$next" = '$' ]; then
        result+='$'
        i=$((i+2))
        continue
      elif [ "$next" = '{' ]; then
        # ${VAR}
        local close=$((i+2))
        while [ "$close" -lt "${#input}" ] && [ "${input:$close:1}" != '}' ]; do
          close=$((close+1))
        done
        varname="${input:$((i+2)):$((close-i-2))}"
        result+="${!varname:-}"
        i=$((close+1))
        continue
      elif printf '%s' "$next" | grep -qE '[a-zA-Z_]'; then
        # $VAR
        local start=$((i+1)) end=$((i+1))
        while [ "$end" -lt "${#input}" ] && printf '%s' "${input:$end:1}" | grep -qE '[a-zA-Z0-9_]'; do
          end=$((end+1))
        done
        varname="${input:$start:$((end-start))}"
        result+="${!varname:-}"
        i="$end"
        continue
      fi
    fi
    result+="$ch"
    i=$((i+1))
  done
  printf '%s' "$result"
}

# 逐行解析 .env，只提取指定 key，不使用 source，不执行命令。
env_get() {
  local key="$1"
  local file="${2:-.env}"
  [ -f "$file" ] || return 1
  local line value
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line#"${line%%[![:space:]]*}"}"
    [ -z "$line" ] && continue
    case "$line" in \#*) continue ;; esac
    case "$line" in
      export\ *) line="${line#export }" ;;
    esac
    case "$line" in
      "${key}="*) value="${line#${key}=}" ;;
      *) continue ;;
    esac
    if [ "${value:0:1}" = "'" ]; then
      # 单引号：纯字面量，不展开、不转义
      value="${value#\'}"
      value="${value%%\'*}"
    elif [ "${value:0:1}" = '"' ]; then
      # 双引号：处理转义序列，然后展开 $VAR
      value="${value#\"}"
      local unescaped="" i=0 ch
      while [ "$i" -lt "${#value}" ]; do
        ch="${value:$i:1}"
        if [ "$ch" = '\' ] && [ "$((i+1))" -lt "${#value}" ]; then
          local nxt="${value:$((i+1)):1}"
          case "$nxt" in
            n) unescaped+=$'\n' ;;
            t) unescaped+=$'\t' ;;
            r) unescaped+=$'\r' ;;
            '"') unescaped+='"' ;;
            '\\') unescaped+='\' ;;
            *) unescaped+="$nxt" ;;
          esac
          i=$((i+2))
        elif [ "$ch" = '"' ]; then
          break
        else
          unescaped+="$ch"
          i=$((i+1))
        fi
      done
      value="$(expand_vars "$unescaped")"
    else
      # 无引号：去行内注释和首尾空白，然后展开 $VAR
      value="${value%%[[:space:]]#*}"
      value="${value#"${value%%[![:space:]]*}"}"
      value="${value%"${value##*[![:space:]]}"}"
      value="$(expand_vars "$value")"
    fi
    printf '%s' "$value"
    return 0
  done < "$file"
  return 1
}

# ---------- 读取配置 ----------

if [ ! -f .env ]; then
  echo "错误：未找到 .env 文件，请先 cp .env.example .env 并填写配置" >&2
  exit 1
fi

MYSQL_ROOT_PASSWORD="$(env_get MYSQL_ROOT_PASSWORD || true)"
MYSQL_DATABASE="$(env_get MYSQL_DATABASE || true)"
MYSQL_DATABASE="${MYSQL_DATABASE:-succucare}"

if [ -z "$MYSQL_ROOT_PASSWORD" ]; then
  echo "错误：.env 中未找到 MYSQL_ROOT_PASSWORD" >&2
  exit 1
fi

# ---------- 参数解析 ----------
MODE="migrate"
FORCE=false
for arg in "$@"; do
  case "$arg" in
    --reset) MODE="reset" ;;
    --force|-y) FORCE=true ;;
    *) echo "未知参数: $arg" >&2; exit 1 ;;
  esac
done

# ---------- 公共函数 ----------
mysql_exec() {
  docker compose exec -T mysql mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$@"
}

mysql_exec_silent() {
  docker compose exec -T mysql mysql -uroot -p"$MYSQL_ROOT_PASSWORD" "$@" 2>/dev/null
}

wait_for_mysql() {
  echo ">>> 等待 MySQL 健康检查通过 ..."
  for i in $(seq 1 60); do
    if docker compose exec -T mysql mysqladmin ping -h localhost -uroot -p"$MYSQL_ROOT_PASSWORD" --silent 2>/dev/null; then
      return 0
    fi
    if [ "$i" -eq 60 ]; then
      echo "错误：MySQL 启动超时" >&2
      exit 1
    fi
    sleep 2
  done
}

ensure_migrations_table() {
  mysql_exec_silent "$MYSQL_DATABASE" -e "
    CREATE TABLE IF NOT EXISTS schema_migrations (
      filename VARCHAR(255) NOT NULL PRIMARY KEY,
      applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
  "
}

is_applied() {
  local filename="$1"
  local count
  count="$(mysql_exec_silent "$MYSQL_DATABASE" -N -e \
    "SELECT COUNT(*) FROM schema_migrations WHERE filename='${filename}';" 2>/dev/null)"
  [ "$count" = "1" ]
}

record_migration() {
  local filename="$1"
  mysql_exec_silent "$MYSQL_DATABASE" -e \
    "INSERT INTO schema_migrations (filename) VALUES ('${filename}');"
}

run_sql_file() {
  local f="$1"
  sed -E \
    -e '/^[Cc][Rr][Ee][Aa][Tt][Ee] [Dd][Aa][Tt][Aa][Bb][Aa][Ss][Ee]/,/;[[:space:]]*$/d' \
    -e '/^[Uu][Ss][Ee][[:space:]]/d' \
    "$f"
}

# ---------- 主流程 ----------
echo ">>> 确保 MySQL 容器已启动 ..."
docker compose up -d mysql
wait_for_mysql

echo ">>> 停止 backend 容器（避免迁移期间连接报错）..."
docker compose stop backend 2>/dev/null || true

if [ "$MODE" = "reset" ]; then
  if [ "$FORCE" = false ]; then
    read -r -p "将删除数据库 [${MYSQL_DATABASE}] 的所有数据并重新初始化，确定？[y/N] " confirm
    case "$confirm" in
      y|Y) ;;
      *) echo "已取消"; exit 0 ;;
    esac
  fi

  echo ">>> 删除并重建数据库 ${MYSQL_DATABASE} ..."
  mysql_exec <<SQL
DROP DATABASE IF EXISTS \`${MYSQL_DATABASE}\`;
CREATE DATABASE \`${MYSQL_DATABASE}\` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;
SQL
  ensure_migrations_table

  echo ">>> 按顺序执行全部迁移脚本 ..."
  shopt -s nullglob
  for f in "$MIGRATIONS_DIR"/*.sql; do
    name="$(basename "$f")"
    echo "  -> ${name}"
    run_sql_file "$f" | mysql_exec "$MYSQL_DATABASE"
    record_migration "$name"
  done
  shopt -u nullglob

else
  echo ">>> 确保数据库 ${MYSQL_DATABASE} 存在 ..."
  mysql_exec -e "CREATE DATABASE IF NOT EXISTS \`${MYSQL_DATABASE}\` DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;"

  ensure_migrations_table

  existing_count="$(mysql_exec_silent "$MYSQL_DATABASE" -N -e "SELECT COUNT(*) FROM schema_migrations;" 2>/dev/null || echo 0)"

  shopt -s nullglob
  files=("$MIGRATIONS_DIR"/*.sql)
  shopt -u nullglob

  if [ "${#files[@]}" -eq 0 ]; then
    echo ">>> ${MIGRATIONS_DIR} 下没有 .sql 文件，无需迁移"
  elif [ "$existing_count" = "0" ]; then
    echo ">>> 检测到已有数据库但无迁移记录，将当前所有迁移标记为基线（不重跑）..."
    for f in "${files[@]}"; do
      name="$(basename "$f")"
      echo "  [baseline] ${name}"
      record_migration "$name"
    done
    echo ">>> 基线建立完成。后续新增的迁移脚本将在下次执行时自动补跑。"
  else
    echo ">>> 检查未执行的迁移脚本 ..."
    applied_any=false
    for f in "${files[@]}"; do
      name="$(basename "$f")"
      if is_applied "$name"; then
        continue
      fi
      echo "  -> ${name}"
      run_sql_file "$f" | mysql_exec "$MYSQL_DATABASE"
      record_migration "$name"
      applied_any=true
    done
    if [ "$applied_any" = false ]; then
      echo ">>> 所有迁移均已执行，数据库已是最新状态"
    fi
  fi
fi

echo ">>> 重新启动 backend ..."
docker compose up -d --no-deps backend

echo ""
if [ "$MODE" = "reset" ]; then
  echo "=== 数据库全量重置完成 ==="
else
  echo "=== 增量迁移完成 ==="
fi
