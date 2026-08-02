#!/bin/sh
# 共享的环境变量校验工具：被 deploy/validate-env.sh（容器内）和
# backend/scripts/test.sh（宿主机）source。
#
# 使用 POSIX sh 语法，兼容 alpine 自带的 /bin/sh。

# trim 首尾空白。
trim() {
  _t=$1
  _t=${_t#"${_t%%[![:space:]]*}"}
  _t=${_t%"${_t##*[![:space:]]}"}
  printf '%s' "$_t"
}

# 与 backend/config/config.go 中的 isPlaceholder 保持同口径：
# 只拦截已知占位词、包含 please-change / change-me / change-this 的值，
# 以及 change-*password*。不会误伤 please-let-me-in 这类真实值。
is_placeholder() {
  _v=$(trim "$1")
  _v=$(printf '%s' "$_v" | tr 'A-Z' 'a-z')
  case "$_v" in
    ""|\
    please-change-this-to-a-long-random-string|\
    change-root-password|\
    change-app-password|\
    change-me|\
    change-me-in-production|\
    succucare-dev-secret-change-me|\
    your-app-id|\
    your-app-secret|\
    your-subscribe-template-id|\
    secret|\
    password|\
    root|\
    test|\
    test-secret)
      return 0 ;;
  esac
  case "$_v" in
    *please-change*|*change-me*|*change-this*) return 0 ;;
  esac
  case "$_v" in
    change-*password*) return 0 ;;
  esac
  return 1
}
