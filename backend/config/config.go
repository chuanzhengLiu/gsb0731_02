package config

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Addr string `mapstructure:"addr"`
	// MySQLDSN 不直接从环境读取，而是由 DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME
	// 拼装而成（见 buildMySQLDSN），确保密码在全链路只出现一次（DB_PASSWORD）。
	MySQLDSN   string `mapstructure:"-"`
	UploadPath string `mapstructure:"upload_path"`
	JWTSecret  string `mapstructure:"jwt_secret"`

	WechatAppID      string `mapstructure:"wechat_appid"`
	WechatSecret     string `mapstructure:"wechat_secret"`
	WechatTemplateID string `mapstructure:"wechat_template_id"`

	// DevLogin 开启后跳过微信 jscode2session，直接登录到固定测试账号（仅用于本地开发）。
	DevLogin bool `mapstructure:"dev_login"`
}

// Load 读取配置。约定：
//   - 数据库连接由分量组装：DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME（无 SUCCU_ 前缀，
//     与 docker-compose、脚本共用同一批变量名）。密码只存在于 DB_PASSWORD，全链路唯一。
//     本地直连和 compose 共用同一份 .env：差异仅 DB_HOST/DB_PORT，compose 通过 environment 覆盖。
//   - 其余敏感项（JWT 密钥、微信密钥）走 viper，统一前缀 SUCCU_（如 SUCCU_JWT_SECRET）。
//   - 本地开发把变量写在项目根目录的 .env（已被 .gitignore 忽略，不入库）；
//     compose 环境由 docker-compose.yml 的 env_file / environment 注入，程序侧读取逻辑完全一致。
//   - 非敏感项（addr、upload_path 等）有内置默认值，也可用同名 SUCCU_ 变量覆盖。
func Load() *Config {
	// 本地场景：把 .env 里的键值灌进进程环境（不覆盖已存在的真实环境变量），
	// 之后统一由 viper / os.Getenv 读取。compose 下变量由 env_file / environment 注入，走同一路径。
	loadDotEnv()

	v := viper.New()
	v.SetEnvPrefix("SUCCU")
	v.AutomaticEnv()

	setDefaults(v)
	bindEnvs(v)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("unmarshal config failed: %v", err)
	}

	// 数据库连接串由分量拼装，密码只来自 DB_PASSWORD。
	cfg.MySQLDSN = buildMySQLDSN()

	// 敏感项必须显式提供，缺失即报错退出，避免“默认值悄悄生效、到底哪个配置起效全靠猜”。
	var missing []string
	if os.Getenv("DB_PASSWORD") == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	if cfg.JWTSecret == "" {
		missing = append(missing, "SUCCU_JWT_SECRET")
	}
	if len(missing) > 0 {
		log.Fatalf("missing required env: %s（本地写进根目录 .env，参考 .env.example；compose 由 env_file 注入）",
			strings.Join(missing, ", "))
	}

	return &cfg
}

// buildMySQLDSN 用 DB_* 分量拼出 go-sql-driver/mysql 的 DSN。
// 密码仅取自 DB_PASSWORD，不在别处重复；host/port 有默认值，compose 场景由 environment 覆盖。
func buildMySQLDSN() string {
	host := envOr("DB_HOST", "127.0.0.1")
	port := envOr("DB_PORT", "3306")
	user := envOr("DB_USER", "root")
	pass := os.Getenv("DB_PASSWORD")
	name := envOr("DB_NAME", "succucare")
	return fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true&charset=utf8mb4",
		user, pass, net.JoinHostPort(host, port), name)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// bindEnvs 为每个键显式绑定环境变量。仅有 AutomaticEnv 时，未出现在默认值里的键
// 在 Unmarshal 阶段可能读不到（viper 已知行为），显式 BindEnv 可确保 SUCCU_* 稳定生效。
func bindEnvs(v *viper.Viper) {
	for _, key := range []string{
		"addr",
		"upload_path",
		"jwt_secret",
		"wechat_appid",
		"wechat_secret",
		"wechat_template_id",
		"dev_login",
	} {
		// BindEnv 仅在 key 为空时返回错误，此处均为常量，忽略返回值。
		_ = v.BindEnv(key)
	}
}

func setDefaults(v *viper.Viper) {
	// 仅为非敏感项设默认值；JWT 密钥不设默认，强制从环境变量提供。
	v.SetDefault("addr", ":8080")
	v.SetDefault("upload_path", "./uploads")
	v.SetDefault("wechat_template_id", "")
	v.SetDefault("dev_login", false)
}

// loadDotEnv 从项目根目录的 .env 读取键值并写入进程环境变量（不覆盖已存在的变量，
// 保证真实环境变量优先）。用标准库解析，不额外引入依赖。
// 兼容不同工作目录：从 backend/ 里 go run，或从仓库根启动。
func loadDotEnv() {
	for _, path := range []string{".env", "../.env", "config/.env"} {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.Trim(strings.TrimSpace(val), `"'`)
			// 已存在的真实环境变量优先，不覆盖。
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, val)
			}
		}
		f.Close()
		return
	}
}
