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
│   ├── config/        # 配置文件示例
│   └── migrations/    # MySQL 初始化脚本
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

### 1. 初始化数据库

迁移脚本不含建库语句，先建库再带库名导入（库名与 `.env` 的 `MYSQL_DATABASE` 保持一致）：

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS succucare DEFAULT CHARACTER SET utf8mb4 DEFAULT COLLATE utf8mb4_unicode_ci;"
mysql -u root -p --default-character-set=utf8mb4 succucare < backend/migrations/001_init.sql
```

> 迁移脚本开头已包含 `SET NAMES utf8mb4;`，命令行再显式指定 `--default-character-set=utf8mb4` 可双重确保中文不会被按 latin1 双重编码成乱码。

### 用 compose 时：一键初始化 / 重置数据库

MySQL 容器只在**数据卷为空的首次启动**时执行 `migrations/` 里的脚本；数据卷存在后，新增迁移不会自动重放。需要初始化或重置时（库会被整体重建，种子数据不会重复插入）：

```bash
docker compose up -d mysql     # 确保 MySQL 在跑
bash scripts/db-reset.sh       # 交互确认后重置；加 --yes 跳过确认
```

脚本直接复用 mysql 容器内由 `.env` 注入的 `MYSQL_ROOT_PASSWORD`，不需要再填密码。

### 2. 启动后端

```bash
cp .env.example .env   # 编辑 .env 填入数据库密码、JWT 密钥等（.env 不入库）
cd backend
go mod tidy
set -a; . ../.env; set +a   # 加载环境变量（或自行 export SUCCU_*）
go run cmd/server/main.go
```

默认监听 `:8080`。

### 3. 导入微信小程序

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

配置统一通过环境变量注入（前缀 `SUCCU_`），本地开发与测试服务器同一套机制；敏感项不设置任何默认值，缺失时服务拒绝启动：

| 环境变量 | 说明 | 必填 |
|----------|------|------|
| `SUCCU_MYSQL_DSN` | MySQL 连接串（compose 部署时由 compose 自动拼装） | 是 |
| `SUCCU_JWT_SECRET` | JWT 签名密钥 | 是 |
| `SUCCU_ADDR` | 监听地址，默认 `:8080` | 否 |
| `SUCCU_UPLOAD_PATH` | 上传目录，默认 `./uploads` | 否 |
| `SUCCU_WECHAT_APPID` / `SUCCU_WECHAT_SECRET` / `SUCCU_WECHAT_TEMPLATE_ID` | 微信小程序相关 | 否 |
| `SUCCU_DEV_LOGIN` | 开发调试：true 时跳过微信登录直接登录测试账号，生产务必 false | 否 |

`docker compose` 会自动读取根目录 `.env`（由 `.env.example` 复制而来）完成注入；`.env` 已在 `.gitignore` 中，切勿提交。

## 运行测试

后端接口采用**集成测试**（httptest 走完整 handler→service→repository→真实 MySQL）。一条命令搞定（首次先 `cp .env.example .env` 填好密钥）：

```bash
bash backend/scripts/test.sh                 # 自动起 MySQL、等就绪、跑全部测试并输出覆盖率
bash backend/scripts/test.sh ./internal/...  # 只跑指定包
bash backend/scripts/test.sh --down          # 跑完顺带 docker compose down（保留数据卷）
```

测试库 `<MYSQL_DATABASE>_test` 由测试基建自动重建，不影响业务库；跑完默认保留 MySQL 运行，方便本地开发复用。

也可直接用本机 Go 指向宿主机映射端口（3307）。先从根目录加载 `.env`（提供 `MYSQL_ROOT_PASSWORD` / `MYSQL_DATABASE`），测试库名为 `${MYSQL_DATABASE}_test`：

```bash
set -a; . .env; set +a
cd backend
TEST_MYSQL_DSN="root:${MYSQL_ROOT_PASSWORD}@tcp(127.0.0.1:3307)/${MYSQL_DATABASE}_test?parseTime=true&charset=utf8mb4" \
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
