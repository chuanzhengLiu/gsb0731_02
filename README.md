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
│   └── migrations/    # MySQL 迁移脚本（按文件名顺序执行）
├── scripts/           # 运维脚本（数据库重置等）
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

```bash
mysql -u root -p --default-character-set=utf8mb4 < backend/migrations/001_init.sql
```

> 迁移脚本开头已包含 `SET NAMES utf8mb4;`，命令行再显式指定 `--default-character-set=utf8mb4` 可双重确保中文不会被按 latin1 双重编码成乱码。

### 2. 启动后端

所有敏感配置（数据库密码、JWT 密钥、微信 Secret）均通过环境变量注入，不再写入代码或配置文件。

**方式一：Docker Compose（推荐，一键启动 MySQL + 后端）**

```bash
cp .env.example .env
# 编辑 .env，至少修改 SUCCU_JWT_SECRET 和 MYSQL_ROOT_PASSWORD
docker compose up -d --build
```

**方式二：本地直接运行 Go**

```bash
cd backend
cp config/config.yaml.example config/config.yaml  # 可选，非敏感配置可用文件
# 通过环境变量注入敏感配置：
export SUCCU_MYSQL_DSN="root:your-password@tcp(127.0.0.1:3306)/succucare?parseTime=true&charset=utf8mb4"
export SUCCU_JWT_SECRET="$(openssl rand -hex 32)"
export SUCCU_DEV_LOGIN=true   # 本地开发跳过微信登录
go mod tidy
go run cmd/server/main.go
```

默认监听 `:8080`。所有环境变量均以 `SUCCU_` 为前缀，详见 [.env.example](.env.example)。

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

所有配置均支持环境变量（前缀 `SUCCU_`），环境变量优先级高于配置文件。

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `SUCCU_ADDR` | 监听地址 | `:8080` |
| `SUCCU_MYSQL_DSN` | MySQL 连接串（必填） | `root@tcp(127.0.0.1:3306)/succucare...`（仅本地无密码开发） |
| `SUCCU_JWT_SECRET` | JWT 签名密钥（生产必填） | 无，生产环境未设置会启动失败 |
| `SUCCU_UPLOAD_PATH` | 图片上传目录 | `./uploads` |
| `SUCCU_WECHAT_APPID` | 微信小程序 AppID | 空 |
| `SUCCU_WECHAT_SECRET` | 微信小程序 Secret | 空 |
| `SUCCU_WECHAT_TEMPLATE_ID` | 订阅消息模板 ID | 空 |
| `SUCCU_DEV_LOGIN` | 开发模式（跳过微信登录） | `false` |

> ⚠️ `SUCCU_DEV_LOGIN=true` 时跳过所有密钥校验，仅用于本地开发。生产环境务必保持 `false` 并设置真实的 JWT 密钥和微信凭证。

## 数据库迁移与重置

迁移脚本放在 `backend/migrations/` 下，按文件名排序执行（如 `001_init.sql`、`002_add_xxx.sql`）。脚本通过 `schema_migrations` 表记录已执行的迁移。

```bash
bash scripts/db-migrate.sh            # 增量迁移：只补跑未执行过的新脚本，不丢数据
bash scripts/db-migrate.sh --reset    # 全量重置：DROP DATABASE 后重放全部脚本（危险）
bash scripts/db-migrate.sh --reset --force   # 跳过确认（CI 用）
bash scripts/db-reset.sh              # 等价于 db-migrate.sh --reset
```

### 增量迁移（默认，推荐）

- **全新部署**：`docker compose up -d` 首次创建数据卷时 initdb 自动建表；之后运行 `db-migrate.sh` 会将现有迁移标记为基线。
- **已有数据的服务器**：首次运行 `db-migrate.sh` 时，若检测到 `schema_migrations` 表为空，会自动将磁盘上所有迁移文件标记为已执行（基线），**不会重跑**，保护现有数据。之后新增 `002_xxx.sql` 再跑一次，只会执行新脚本。
- 脚本自动从 `.env` 读取数据库密码（解析规则与 docker compose 对齐，支持引号和特殊字符）。

### 全量重置

`--reset` 会 DROP 整个数据库后重建。仅在开发环境或确定要清空数据时使用，生产环境请先备份。

### 编写迁移脚本的注意事项

- 文件名用数字前缀保证顺序：`001_init.sql`、`002_add_column.sql`
- 增量模式下每个脚本只执行一次，不需要幂等；但重置模式会从头重放全部脚本，建议建表用 `CREATE TABLE IF NOT EXISTS`
- 不要在迁移脚本里写 `USE 数据库名`（脚本会自动指定）；`CREATE DATABASE` 也会被过滤掉

## 运行测试

后端接口采用**集成测试**（httptest 走完整 handler→service→repository→真实 MySQL），需要一个 MySQL（会自动重建独立测试库 `succucare_test`，不影响业务库）。

最简单的方式是复用 `docker compose` 起的 MySQL：

```bash
docker compose up -d mysql       # 确保 MySQL 在跑
bash backend/scripts/test.sh     # 在 golang 容器里跑全部测试并输出覆盖率
```

也可直接用本机 Go 指向宿主机映射端口（3307）：

```bash
cd backend
TEST_MYSQL_DSN='root:your-password@tcp(127.0.0.1:3307)/succucare_test?parseTime=true&charset=utf8mb4' \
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
