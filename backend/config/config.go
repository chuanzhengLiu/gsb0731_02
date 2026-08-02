package config

import (
	"log"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Addr       string `mapstructure:"addr"`
	MySQLDSN   string `mapstructure:"mysql_dsn"`
	UploadPath string `mapstructure:"upload_path"`
	JWTSecret  string `mapstructure:"jwt_secret"`

	WechatAppID      string `mapstructure:"wechat_appid"`
	WechatSecret     string `mapstructure:"wechat_secret"`
	WechatTemplateID string `mapstructure:"wechat_template_id"`

	DevLogin bool `mapstructure:"dev_login"`
}

func Load() *Config {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	v.SetEnvPrefix("SUCCU")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	bindEnvs(v)
	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("read config failed: %v", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("unmarshal config failed: %v", err)
	}

	validate(&cfg)

	return &cfg
}

func bindEnvs(v *viper.Viper) {
	_ = v.BindEnv("mysql_dsn")
	_ = v.BindEnv("jwt_secret")
	_ = v.BindEnv("wechat_appid")
	_ = v.BindEnv("wechat_secret")
	_ = v.BindEnv("wechat_template_id")
	_ = v.BindEnv("addr")
	_ = v.BindEnv("upload_path")
	_ = v.BindEnv("dev_login")
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("addr", ":8080")
	v.SetDefault("mysql_dsn", "root@tcp(127.0.0.1:3306)/succucare?parseTime=true&charset=utf8mb4")
	v.SetDefault("upload_path", "./uploads")
	v.SetDefault("wechat_template_id", "")
	v.SetDefault("dev_login", false)
}

func validate(cfg *Config) {
	if cfg.DevLogin {
		return
	}
	if cfg.JWTSecret == "" {
		log.Fatal("SUCCU_JWT_SECRET 未设置：生产环境必须通过环境变量提供 JWT 密钥")
	}
	weakSecrets := []string{
		"change-me",
		"change-me-in-production",
		"please-change-this-to-a-random-secret",
	}
	for _, weak := range weakSecrets {
		if cfg.JWTSecret == weak {
			log.Fatalf("SUCCU_JWT_SECRET 使用了占位值，请在环境变量中设置真实密钥（例如 openssl rand -hex 32）")
		}
	}
	if cfg.MySQLDSN == "" {
		log.Fatal("SUCCU_MYSQL_DSN 未设置：必须通过环境变量提供数据库连接串")
	}
	if !strings.Contains(cfg.MySQLDSN, "@") {
		log.Fatal("SUCCU_MYSQL_DSN 格式异常，缺少认证信息")
	}
}
