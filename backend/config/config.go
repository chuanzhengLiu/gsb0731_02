package config

import (
	"fmt"
	"log"
	"strings"

	mysqldrv "github.com/go-sql-driver/mysql"
	"github.com/spf13/viper"
)

type Config struct {
	Addr       string `mapstructure:"addr"`
	MySQLDSN   string `mapstructure:"mysql_dsn"`
	UploadPath string `mapstructure:"upload_path"`
	JWTSecret  string `mapstructure:"jwt_secret"`

	MySQLHost     string `mapstructure:"mysql_host"`
	MySQLPort     string `mapstructure:"mysql_port"`
	MySQLUser     string `mapstructure:"mysql_user"`
	MySQLPassword string `mapstructure:"mysql_password"`
	MySQLDatabase string `mapstructure:"mysql_database"`

	WechatAppID      string `mapstructure:"wechat_appid"`
	WechatSecret     string `mapstructure:"wechat_secret"`
	WechatTemplateID string `mapstructure:"wechat_template_id"`

	DevLogin bool `mapstructure:"dev_login"`
}

var keys = []string{
	"addr",
	"mysql_dsn",
	"upload_path",
	"jwt_secret",
	"mysql_host",
	"mysql_port",
	"mysql_user",
	"mysql_password",
	"mysql_database",
	"wechat_appid",
	"wechat_secret",
	"wechat_template_id",
	"dev_login",
}

func Load() *Config {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetEnvPrefix("SUCCU")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))
	v.AutomaticEnv()

	setDefaults(v)
	for _, k := range keys {
		_ = v.BindEnv(k)
	}

	_ = v.BindEnv("mysql_host", "MYSQL_HOST")
	_ = v.BindEnv("mysql_port", "MYSQL_PORT")
	_ = v.BindEnv("mysql_user", "MYSQL_USER", "MYSQL_ROOT_USER")
	_ = v.BindEnv("mysql_password", "MYSQL_PASSWORD", "MYSQL_ROOT_PASSWORD")
	_ = v.BindEnv("mysql_database", "MYSQL_DATABASE")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("read config failed: %v", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("unmarshal config failed: %v", err)
	}

	cfg.buildMySQLDSN()
	validate(&cfg)
	return &cfg
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("addr", ":8080")
	v.SetDefault("upload_path", "./uploads")
	v.SetDefault("wechat_template_id", "")
	v.SetDefault("dev_login", false)
	v.SetDefault("mysql_port", "3306")
	v.SetDefault("mysql_database", "succucare")

	for _, k := range []string{
		"mysql_dsn",
		"mysql_host",
		"mysql_user",
		"mysql_password",
		"jwt_secret",
		"wechat_appid",
		"wechat_secret",
	} {
		v.SetDefault(k, "")
	}
}

func (cfg *Config) buildMySQLDSN() {
	if cfg.MySQLDSN != "" {
		return
	}
	if cfg.MySQLHost == "" || cfg.MySQLUser == "" || cfg.MySQLPassword == "" {
		return
	}
	port := cfg.MySQLPort
	if port == "" {
		port = "3306"
	}
	db := cfg.MySQLDatabase
	if db == "" {
		db = "succucare"
	}
	mc := mysqldrv.NewConfig()
	mc.User = cfg.MySQLUser
	mc.Passwd = cfg.MySQLPassword
	mc.Net = "tcp"
	mc.Addr = cfg.MySQLHost + ":" + port
	mc.DBName = db
	mc.ParseTime = true
	mc.Params = map[string]string{"charset": "utf8mb4"}
	cfg.MySQLDSN = mc.FormatDSN()
}

func validate(cfg *Config) {
	var problems []string

	if strings.TrimSpace(cfg.MySQLDSN) == "" {
		problems = append(problems, "mysql 连接未配置：请设置 SUCCU_MYSQL_DSN，或同时设置 MYSQL_HOST / MYSQL_USER / MYSQL_PASSWORD / MYSQL_DATABASE")
	}
	if cfg.MySQLPassword != "" && isPlaceholder(cfg.MySQLPassword) {
		problems = append(problems, placeholderMsg("MYSQL_PASSWORD"))
	}

	if strings.TrimSpace(cfg.JWTSecret) == "" {
		problems = append(problems, "jwt_secret 未配置：请设置 SUCCU_JWT_SECRET")
	} else if isPlaceholder(cfg.JWTSecret) {
		problems = append(problems, placeholderMsg("SUCCU_JWT_SECRET"))
	} else if len(cfg.JWTSecret) < 16 {
		problems = append(problems, fmt.Sprintf("jwt_secret 长度仅 %d，生产环境建议至少 32 位随机字符串", len(cfg.JWTSecret)))
	}

	if strings.TrimSpace(cfg.WechatAppID) != "" && isPlaceholder(cfg.WechatAppID) {
		problems = append(problems, placeholderMsg("SUCCU_WECHAT_APPID"))
	}
	if strings.TrimSpace(cfg.WechatSecret) != "" && isPlaceholder(cfg.WechatSecret) {
		problems = append(problems, placeholderMsg("SUCCU_WECHAT_SECRET"))
	}

	if !cfg.DevLogin {
		if strings.TrimSpace(cfg.WechatAppID) == "" || strings.TrimSpace(cfg.WechatSecret) == "" {
			problems = append(problems, "wechat_appid / wechat_secret 未配置：若仅本地联调，可设置 SUCCU_DEV_LOGIN=true")
		}
	}

	if len(problems) > 0 {
		for _, p := range problems {
			log.Printf("config: %s", p)
		}
		log.Fatal("config: 存在未解决的配置问题，请修改后再启动")
	}
}

// isPlaceholder 识别 .env.example 中自带的模板占位值，防止照抄不改就启动。
func isPlaceholder(s string) bool {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "",
		"please-change-this-to-a-long-random-string",
		"change-root-password",
		"change-app-password",
		"change-me",
		"change-me-in-production",
		"succucare-dev-secret-change-me",
		"your-app-id",
		"your-app-secret",
		"your-subscribe-template-id",
		"secret",
		"password",
		"root",
		"test",
		"test-secret":
		return true
	}
	return strings.Contains(v, "please-change") ||
		strings.Contains(v, "change-me") ||
		strings.Contains(v, "change-this") ||
		(strings.HasPrefix(v, "change-") && strings.Contains(v, "password"))
}

func placeholderMsg(field string) string {
	return fmt.Sprintf("%s 为空或使用了模板占位值，请改成真实值后再启动", field)
}
