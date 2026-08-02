#!/usr/bin/env bash
# 从根目录 .env 安全读取单个变量的值，不整体 source。
# 之所以不 source：.env 里的值可能含空格、圆括号、& 等 shell 特殊字符，
# 在 set -e 下 source 会因语法错误直接中断整条链路。这里只做「取指定 key 的原始值」。
#
# 用法：dotenv_get KEY [默认值]
#   优先取进程已有的同名环境变量；否则从 .env 里找 KEY=... 并去掉包裹引号。

# 定位仓库根目录（本文件位于 backend/scripts/）
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
_DOTENV_FILE="$REPO_ROOT/.env"

dotenv_get() {
  local key="$1" def="${2:-}"
  # 已存在的真实环境变量优先
  if [ -n "${!key:-}" ]; then
    printf '%s' "${!key}"
    return 0
  fi
  if [ -f "$_DOTENV_FILE" ]; then
    # 取最后一次匹配的 KEY=...，剥掉行首空白、key= 前缀，再去掉成对的首尾引号
    local line
    line="$(grep -E "^[[:space:]]*${key}=" "$_DOTENV_FILE" | tail -n1)"
    if [ -n "$line" ]; then
      local val="${line#*=}"
      # 去掉两端空白
      val="${val#"${val%%[![:space:]]*}"}"
      val="${val%"${val##*[![:space:]]}"}"
      # 去掉成对的首尾双引号或单引号
      if [ ${#val} -ge 2 ]; then
        case "$val" in
          \"*\") val="${val#\"}"; val="${val%\"}" ;;
          \'*\') val="${val#\'}"; val="${val%\'}" ;;
        esac
      fi
      printf '%s' "$val"
      return 0
    fi
  fi
  printf '%s' "$def"
}

# compose_cmd：统一的 docker compose 调用（固定 -f 到本仓库的 compose 文件、--env-file 到 .env），
# 这样不管在哪个目录、用什么项目名跑，脚本都能对准同一套服务，不依赖写死的容器名/网络名。
compose_cmd() {
  docker compose -f "$REPO_ROOT/docker-compose.yml" --env-file "$_DOTENV_FILE" "$@"
}

# compose_network：从 compose 实际环境里拿 mysql 容器所在的网络名（而不是写死 succucare_default）。
compose_network() {
  local cid
  cid="$(compose_cmd ps -q mysql 2>/dev/null | head -n1)"
  [ -n "$cid" ] || return 1
  docker inspect "$cid" --format '{{range $k,$_ := .NetworkSettings.Networks}}{{$k}}{{"\n"}}{{end}}' | head -n1
}
