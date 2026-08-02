#!/bin/sh
# compose 启动前校验：照抄 .env.example 中的占位值时，整个栈拒绝启动。
# 报错只打印变量名和原因，不回显密码/密钥本身，避免明文进入容器日志。
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
. "$SCRIPT_DIR/lib.sh"

fail=0
check_required() {
  name=$1; value=$2
  value=$(trim "$value")
  if [ -z "$value" ]; then
    echo "envcheck: $name 为空，请在 .env 中设置真实值" >&2
    fail=1
  elif is_placeholder "$value"; then
    echo "envcheck: $name 使用了模板占位值，请在 .env 中改成真实值" >&2
    fail=1
  fi
}

check_required MYSQL_ROOT_PASSWORD "${MYSQL_ROOT_PASSWORD:-}"
check_required MYSQL_PASSWORD "${MYSQL_PASSWORD:-}"
check_required SUCCU_JWT_SECRET "${SUCCU_JWT_SECRET:-}"

# 微信凭据：仅在非 dev_login 模式下强制要求，且不允许保留 your-app-* 占位值。
case "$(trim "${SUCCU_DEV_LOGIN:-false}")" in
  true|TRUE|1|yes|YES) ;;
  *)
    check_required SUCCU_WECHAT_APPID "${SUCCU_WECHAT_APPID:-}"
    check_required SUCCU_WECHAT_SECRET "${SUCCU_WECHAT_SECRET:-}"
    ;;
esac

if [ "$fail" != "0" ]; then
  echo "envcheck: 检测到为空或未修改的占位值，已阻止启动。" >&2
  exit 1
fi
echo "envcheck: ok"
