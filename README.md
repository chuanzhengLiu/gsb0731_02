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
│   ├── config/        # 配置加载（viper + DB_*/SUCCU_* 环境变量）
│   ├── scripts/       # db.sh 初始化/重置、test.sh 一键测试、env.sh 读 .env
│   └── migrations/    # 建表(001_schema) + 种子(002_seed)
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
- 前端：微信小程序原生框架
- 认证：JWT
- 部署：可执行二进制 + Nginx / 云服务器

## 快速开始

### 1. 准备环境变量

敏感信息（数据库密码、JWT 密钥、微信密钥）统一放在项目根目录的 `.env`，
本地直连和服务器 compose **共用同一份**。`.env` 已被 `.gitignore` 忽略，不会入库。

```bash
cp .env.example .env
# 编辑 .env，至少填 DB_PASSWORD / SUCCU_JWT_SECRET
```

数据库密码只出现在 `DB_PASSWORD` 一处：mysql 容器用它做 root 密码，后端用 `DB_HOST/
DB_PORT/DB_USER/DB_PASSWORD/DB_NAME` 拼出连接串。改密码只改这一个变量，全链路自动一致。

### 2. 启动（推荐：单机 compose 一键起）

```bash
docker compose up -d --build     # 首次启动会自动导入建表 + 种子数据
docker compose logs -f backend
```

compose 会用 `environment` 把 `DB_HOST=mysql / DB_PORT=3306` 覆盖给后端，其余（尤其
`DB_PASSWORD`）复用 `.env`。所以同一份 `.env` 既能本地直连、也能在 compose 里跑。

本地直接 `go run`（连 compose 映射到宿主机 3307 的 MySQL）：

```bash
cd backend
go mod tidy
go run cmd/server/main.go
```

本地会自动加载根目录 `.env`（`.env` 里 `DB_HOST=127.0.0.1 / DB_PORT=3307`）。
缺少 `DB_PASSWORD` 或 `SUCCU_JWT_SECRET` 会直接报错退出，避免默认值悄悄生效。默认监听 `:8080`。

### 3. 数据库初始化 / 重置

迁移分两段：`migrations/001_schema.sql`（建表）+ `migrations/002_seed.sql`（种子，
用 `INSERT IGNORE` 幂等，重复执行不翻倍）。首次 `docker compose up` 时二者按序自动导入。
但 MySQL 的 initdb 机制**只在数据卷为空的首次启动生效**——数据卷已存在时不会重放。
需要显式初始化或清库重置时用 `scripts/db.sh`（密码、库名都复用 `.env` 的 `DB_PASSWORD` / `DB_NAME`）：

```bash
bash backend/scripts/db.sh init    # 幂等：建表 + 灌种子（可反复跑，行数不翻倍）
bash backend/scripts/db.sh reset   # 危险：按 DB_NAME 删库重建并重灌种子（清空业务数据，需确认）
```

> 库名由 `.env` 的 `DB_NAME` 统一决定：mysql 建它、后端连它、`db.sh` 也操作它。改 `DB_NAME`
> 三处一起变，不会出现「reset 一个库、迁移写进另一个库」的错位。
> 彻底清空并重来也可以用 `docker compose down -v` 删掉数据卷，下次 `up` 又会自动初始化。

### 4. 导入微信小程序

1. 打开微信开发者工具，导入 `miniapp` 目录。
2. 修改 `miniapp/app.js` 中的 `apiBase` 为你的后端地址。
3. 修改 `miniapp/project.config.json` 中的 `appid`。
4. 真机调试需在小程序后台配置服务器域名和业务域名。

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

## 配置项

配置通过环境变量提供（本地写进根目录 `.env`，compose 由 `env_file` / `environment` 注入）。
完整模板见 `.env.example`。

数据库连接由分量组装，密码全链路只在 `DB_PASSWORD` 出现一次：

| 环境变量 | 说明 | 默认 / 必填 |
|----------|------|-------------|
| `DB_PASSWORD` | MySQL root 密码（mysql 容器与后端 DSN 共用） | 必填 |
| `DB_HOST` | 数据库主机；compose 内由 `environment` 覆盖为 `mysql` | 默认 `127.0.0.1` |
| `DB_PORT` | 数据库端口；compose 内覆盖为 `3306` | 默认 `3306`，本地直连用 `3307` |
| `DB_USER` | 数据库用户 | 默认 `root` |
| `DB_NAME` | 数据库名 | 默认 `succucare` |

其余项走 viper，前缀 `SUCCU_`：

| 环境变量 | 说明 | 是否必填 |
|----------|------|----------|
| `SUCCU_JWT_SECRET` | JWT 签名密钥 | 必填 |
| `SUCCU_WECHAT_APPID` | 微信小程序 AppID | 微信登录需要 |
| `SUCCU_WECHAT_SECRET` | 微信小程序 Secret | 微信登录需要 |
| `SUCCU_WECHAT_TEMPLATE_ID` | 订阅消息模板 ID | 可选 |
| `SUCCU_ADDR` | 监听地址，默认 `:8080` | 可选 |
| `SUCCU_UPLOAD_PATH` | 上传目录，默认 `./uploads` | 可选 |
| `SUCCU_DEV_LOGIN` | `true` 时跳过微信登录直接登录测试账号，生产务必 `false` | 可选 |

## 运行测试

后端接口采用**集成测试**（httptest 走完整 handler→service→repository→真实 MySQL），
使用独立测试库（默认 `${DB_NAME}_test`，不影响业务库，测试代码会自动重建它）。

一条命令搞定——脚本会自动拉起 mysql、等它健康、从 compose 实际环境拿网络名，再在容器里跑测试：

```bash
bash backend/scripts/test.sh                 # 跑全部包并输出覆盖率
bash backend/scripts/test.sh ./internal/...  # 只跑指定包
```

不依赖写死的网络名 / 容器名，换个 compose 项目名也不会挂。密码、库名都复用 `.env` 里那套 `DB_*` 变量。

也可直接用本机 Go 指向宿主机映射端口（`.env` 的 `DB_PORT`，默认 3307）。密码复用 `.env` 的
`DB_PASSWORD`，用脚本提供的 `dotenv_get` 安全取值（不整体 source，避免特殊字符把脚本搞挂）：

```bash
cd backend
. scripts/env.sh
PORT="$(dotenv_get DB_PORT 3307)"; DB="$(dotenv_get DB_NAME succucare)"
TEST_MYSQL_DSN="root:$(dotenv_get DB_PASSWORD)@tcp(127.0.0.1:${PORT})/${DB}_test?parseTime=true&charset=utf8mb4" \
  go test ./... -cover
```

> 未设置 `TEST_MYSQL_DSN` 时，集成测试会自动 `SKIP`，`go test ./...` 依旧通过（退出码 0），方便无数据库环境下做编译检查。

## 后续建议

- 将品种库扩展至 200+ 条，按科属分类。
- 接入微信小程序订阅消息正式推送。
- 对上传图片进行压缩与水印处理。
- 增加评论回复、消息通知、用户关注。
- 补充 OpenAPI 文档（后端接口已有集成测试，见「运行测试」）。

## License

MIT
