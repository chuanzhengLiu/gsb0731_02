# SuccuCare 后端

## 运行

**通过 Docker Compose（推荐）：** 在项目根目录操作，详见根目录 README。

**本地直接运行：**

```bash
cd backend
# 可选：复制配置文件模板（非敏感配置可用文件，敏感配置用环境变量）
# cp config/config.yaml.example config/config.yaml

# 必填环境变量：
export SUCCU_MYSQL_DSN="root:your-password@tcp(127.0.0.1:3306)/succucare?parseTime=true&charset=utf8mb4"
export SUCCU_JWT_SECRET="$(openssl rand -hex 32)"
# 本地开发可开启跳过微信登录：
export SUCCU_DEV_LOGIN=true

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
- `migrations/001_init.sql`：数据库初始化脚本

## 环境变量

所有配置项均支持环境变量，前缀为 `SUCCU_`，例如：

```bash
export SUCCU_MYSQL_DSN="..."
export SUCCU_JWT_SECRET="..."
export SUCCU_WECHAT_APPID="..."
```
