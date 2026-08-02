#!/bin/sh
# 包装 MySQL 官方镜像的 entrypoint：
# 先校验与数据库相关的环境变量（拦截 .env.example 里的占位 root/业务密码），
# 通过后再 exec 原始 docker-entrypoint.sh，确保即使使用
# `docker compose up --no-deps mysql` 也无法用占位密码把 MySQL 拉起来。
#
# 注意：MySQL 容器内没有 SUCCU_JWT_SECRET / 微信凭据，这些只由 envcheck
# 服务（alpine）和后端 Go 进程校验；这里只检查 MYSQL_*。
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$SCRIPT_DIR/lib.sh"

fail=0
for name in MYSQL_ROOT_PASSWORD MYSQL_PASSWORD; do
  eval "val=\${$name:-}"
  val=$(trim "$val")
  if [ -z "$val" ]; then
    echo "envcheck: $name 为空，请在 .env 中设置真实值" >&2
    fail=1
  elif is_placeholder "$val"; then
    echo "envcheck: $name 使用了模板占位值，请在 .env 中改成真实值" >&2
    fail=1
  fi
done

if [ "$fail" != "0" ]; then
  echo "envcheck: 检测到为空或未修改的占位值，已阻止 mysql 启动。" >&2
  exit 1
fi

exec /usr/local/bin/docker-entrypoint.sh "$@"
