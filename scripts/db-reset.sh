#!/usr/bin/env bash
# 兼容入口：等价于 bash scripts/db-migrate.sh --reset "$@"
# 新代码请直接使用 db-migrate.sh（默认增量模式，不丢数据）。
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash scripts/db-migrate.sh --reset "$@"
