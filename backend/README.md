# SuccuCare 后端

## 运行

```bash
cp ../.env.example ../.env   # 首次使用，编辑填入真实密钥
cd backend
go mod tidy
set -a; . ../.env; set +a
go run cmd/server/main.go
```

也可 `cp config/config.yaml.example config/config.yaml` 写本地配置（已 gitignore），但环境变量优先级更高，敏感项建议一律走环境变量。

## 目录说明

- `cmd/server`：程序入口
- `internal/handler`：Gin HTTP 路由处理
- `internal/service`：业务逻辑
- `internal/repository`：MySQL 数据访问
- `internal/model`：领域模型
- `internal/middleware`：JWT 鉴权
- `pkg/wechat`：微信接口封装
- `pkg/upload`：文件上传
- `migrations/001_init.sql`：数据库初始化脚本

## 环境变量

所有配置项均支持环境变量，前缀为 `SUCCU_`，例如：

```bash
export SUCCU_MYSQL_DSN="..."
export SUCCU_JWT_SECRET="..."
export SUCCU_WECHAT_APPID="..."
```
