# SuccuCare 后端

## 运行

```bash
# 敏感配置放在仓库根目录 .env（不入库），本地与服务器 compose 共用同一套
cp ../.env.example ../.env
# 编辑 .env，至少填 DB_PASSWORD / SUCCU_JWT_SECRET
go mod tidy
go run cmd/server/main.go
```

## 目录说明

- `cmd/server`：程序入口
- `internal/handler`：Gin HTTP 路由处理
- `internal/service`：业务逻辑
- `internal/repository`：MySQL 数据访问
- `internal/model`：领域模型
- `internal/middleware`：JWT 鉴权
- `pkg/wechat`：微信接口封装
- `pkg/upload`：文件上传
- `migrations/001_schema.sql`：建表脚本（不含库创建 / 种子）
- `migrations/002_seed.sql`：种子数据（`INSERT IGNORE`，可重复执行不翻倍）
- `scripts/db.sh`：数据库初始化 / 重置入口（`init` / `reset`，库名走 `DB_NAME`）
- `scripts/test.sh`：一键跑集成测试（自动拉起 mysql、取网络名、容器内执行）
- `scripts/env.sh`：从 `.env` 安全读取单个变量的辅助函数（`dotenv_get` / `compose_cmd` / `compose_network`）

## 环境变量

数据库连接由分量组装，密码只在 `DB_PASSWORD` 出现一次；其余项走 viper，前缀 `SUCCU_`。
完整清单见仓库根目录的 `.env.example` 与主 README「配置项」一节，例如：

```bash
export DB_PASSWORD="..."          # mysql 与后端 DSN 共用的唯一密码
export SUCCU_JWT_SECRET="..."
export SUCCU_WECHAT_APPID="..."
```
