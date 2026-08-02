# SuccuCare — 多肉植物养护日历

一个面向多肉爱好者的微信小程序，帮助用户管理植物档案、自动生成养护提醒、记录生长过程、诊断常见问题，并在社区广场分享成长点滴。

## 项目结构

```
SuccuCare/
├── backend/           # 后端服务（Go + Gin + MySQL 8）
│   ├── cmd/server/    # 服务入口
│   ├── internal/      # 业务代码
│   │   ├── handler/   # HTTP 处理器
│   │   ├── model/     # 数据模型
│   │   ├── repository/# 数据访问层
│   │   ├── service/   # 业务逻辑层
│   │   └── middleware/# JWT 鉴权中间件
│   ├── pkg/           # 公共包
│   │   ├── response/  # 统一响应
│   │   ├── upload/    # 图片上传
│   │   └── wechat/    # 微信小程序 API 封装
│   ├── config/        # 非敏感配置示例
│   └── migrations/    # MySQL 初始化脚本
├── .env.example       # 环境变量模板（复制为 .env 后修改）
└── miniapp/           # 微信小程序前端
    ├── pages/         # 页面
    ├── components/    # 组件
    └── utils/         # 工具与 API 封装
```

## 核心功能

- 微信一键登录（`wx.login` + `jscode2session`）
- 植物档案：从品种库选择或自定义品种，记录入手日期、盆器、状态、位置
- 养护日历：根据品种习性自动生成浇水 / 施肥 / 换盆 / 度夏提醒
- 提醒推送：基于微信小程序订阅消息（开发中，已留接口）
- 生长记录：拍照上传，时间轴展示，支持对比图
- 状态诊断：选择症状返回处理建议
- 繁殖记录：独立追踪叶插 / 砍头繁殖
- 社区广场：发布图文、点赞、评论

## 技术栈

- 后端：Go 1.21 + Gin + sqlx + MySQL 8
- 配置：viper + 环境变量（`SUCCU_` 前缀）
- 前端：微信小程序原生框架
- 认证：JWT
- 部署：单机 docker compose（MySQL + backend）

## 配置方式

敏感信息（数据库密码、JWT 密钥、微信 Secret）**不再提交到仓库**，统一由根目录 `.env` 提供。

```bash
cp .env.example .env
# 编辑 .env，至少修改：
#   MYSQL_ROOT_PASSWORD
#   MYSQL_PASSWORD
#   SUCCU_JWT_SECRET
```

后端识别的主要变量：

| 变量 | 说明 |
|------|------|
| `SUCCU_JWT_SECRET` | JWT 签名密钥，必填，长度建议 32+ |
| `SUCCU_DEV_LOGIN` | `true` 时跳过微信校验直接登录测试账号，生产必须 `false` |
| `SUCCU_WECHAT_APPID` / `SUCCU_WECHAT_SECRET` | 微信小程序凭据，`SUCCU_DEV_LOGIN=false` 时必填 |
| `SUCCU_WECHAT_TEMPLATE_ID` | 订阅消息模板 ID，可选 |
| `SUCCU_ADDR` | 监听地址，默认 `:8080` |
| `SUCCU_UPLOAD_PATH` | 上传目录，默认 `./uploads` |
| `SUCCU_MYSQL_DSN` | 完整 DSN；若设置则优先使用 |
| `MYSQL_HOST` / `MYSQL_PORT` / `MYSQL_USER` / `MYSQL_PASSWORD` / `MYSQL_DATABASE` | 未设置 DSN 时自动拼装，compose 内由服务统一注入 |

非敏感默认项仍可放在 `backend/config/config.yaml`（该文件已被 git 与 docker ignore）。

## 本地启动（docker compose，推荐）

```bash
cp .env.example .env
# 修改 .env 中的密码与密钥
docker compose up -d --build
docker compose logs -f backend
```

启动后：
- 后端：`http://localhost:8080`
- MySQL：宿主机 `127.0.0.1:${MYSQL_HOST_PORT:-3307}`（容器内为 `mysql:3306`）

停止：

```bash
docker compose down            # 停止，保留数据
docker compose down -v         # 停止并清空数据库
```

### 配置校验机制

为了防止照抄 `.env.example` 就把服务拉起来，compose 做了两层校验：

1. `envcheck` 服务：在 mysql/backend 之前运行 [validate-env.sh](file:///Users/lcz/GSB/ai-eval-workspace/sessions/code-eval-gsb/session-gsb1v1/source%20code/gsb0731_02/gsb0731_02-tony/deploy/validate-env.sh)，检测到 `please-change-*`、`change-*-password` 等占位值就退出，阻止整个栈启动。
2. MySQL 自身的 entrypoint 包装：即使使用 `docker compose up --no-deps mysql` 绕过 `envcheck`，mysql 容器启动时也会再执行一次同样的校验。

校验脚本和测试脚本共用 [deploy/lib.sh](file:///Users/lcz/GSB/ai-eval-workspace/sessions/code-eval-gsb/session-gsb1v1/source%20code/gsb0731_02/gsb0731_02-tony/deploy/lib.sh) 中的占位值规则。

> 注意：`docker compose start` 只会启动**已存在**的容器，不会重新创建，也不会重新读取 `.env` 或挂载新脚本。如果之前用占位密码创建过容器，必须先 `docker compose down` 再 `up`，新的校验才会生效。修改 `.env` 后同样需要 `up -d`（会重建容器）而不是 `start`。


## 本地直接运行后端（不通过 compose）

先启动 compose 中的 MySQL，或准备一个可用的 MySQL 8：

```bash
cd backend
cp config/config.yaml.example config/config.yaml   # 可选，只放非敏感项
set -a; . ../.env; set +a                          # 加载根目录 .env
go mod download
go run ./cmd/server
```

`MYSQL_HOST/PORT` 默认指向 `127.0.0.1:3307`，即 compose 映射出来的 MySQL。

### 初始化数据库（非 compose 场景）

compose 会在首次启动时自动导入 `backend/migrations/001_init.sql`。若手动部署 MySQL：

```bash
mysql -h 127.0.0.1 -P 3307 -u root -p \
  --default-character-set=utf8mb4 < backend/migrations/001_init.sql
```

## 导入微信小程序

1. 打开微信开发者工具，导入 `miniapp` 目录。
2. 修改 [app.js](file:///Users/lcz/GSB/ai-eval-workspace/sessions/code-eval-gsb/session-gsb1v1/source%20code/gsb0731_02/gsb0731_02-tony/miniapp/app.js) 中的 `apiBase` 为你的后端地址。
3. 真机调试需在小程序后台配置服务器域名和业务域名。

## 后端 API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/v1/auth/login | 微信登录 |
| GET  | /api/v1/user/me | 当前用户 |
| GET  | /api/v1/species | 品种列表 |
| POST | /api/v1/plants | 添加植物 |
| GET  | /api/v1/plants | 我的植物 |
| GET  | /api/v1/care-tasks/calendar | 养护日历 |
| POST | /api/v1/care-tasks/:id/complete | 完成任务 |
| POST | /api/v1/growth-records | 新增生长记录 |
| POST | /api/v1/propagations | 新增繁殖记录 |
| POST | /api/v1/diagnosis | 状态诊断 |
| GET  | /api/v1/posts | 社区帖子 |
| POST | /api/v1/posts/:id/like | 点赞/取消点赞 |
| POST | /api/v1/posts/:id/comments | 评论 |
| POST | /api/v1/upload/image | 图片上传 |

## 运行测试

集成测试会自动重建独立测试库 `succucare_test`，不影响业务库。先启动 compose 的 MySQL：

```bash
docker compose up -d mysql
bash backend/scripts/test.sh
```

也可直接用本机 Go 指向宿主机映射端口：

```bash
cd backend
set -a; . ../.env; set +a
TEST_MYSQL_DSN="${MYSQL_USER}:${MYSQL_PASSWORD}@tcp(127.0.0.1:${MYSQL_HOST_PORT:-3307})/succucare_test?parseTime=true&charset=utf8mb4" \
  go test ./... -cover
```

未设置 `TEST_MYSQL_DSN` 时，集成测试会自动 `SKIP`，方便无数据库环境下做编译检查。

## 部署到测试服务器

保持单机 compose 即可：

```bash
git clone <repo>
cd <repo>
cp .env.example .env
vim .env                       # 填入强密码、正式 JWT 密钥、微信凭据，SUCCU_DEV_LOGIN=false
docker compose up -d --build
```

上线前务必确认：

- `.env` 不在仓库中（`.gitignore` 已忽略）
- `SUCCU_DEV_LOGIN=false`
- `SUCCU_JWT_SECRET` 已替换为随机长字符串
- `MYSQL_ROOT_PASSWORD` / `MYSQL_PASSWORD` 已修改
- 之前提交过的明文密钥视为已泄露，应在微信后台与数据库侧轮换

## License

MIT
