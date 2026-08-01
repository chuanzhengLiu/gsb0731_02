package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Addr       string `mapstructure:"addr"`
	MySQLDSN   string `mapstructure:"mysql_dsn"`
	UploadPath string `mapstructure:"upload_path"`
	JWTSecret  string `mapstructure:"jwt_secret"`

	WechatAppID     string `mapstructure:"wechat_appid"`
	WechatSecret    string `mapstructure:"wechat_secret"`
	WechatTemplateID string `mapstructure:"wechat_template_id"`

	// DevLogin 开启后跳过微信 jscode2session，直接登录到固定测试账号（仅用于本地开发）。
	DevLogin bool `mapstructure:"dev_login"`
}

func Load() *Config {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetEnvPrefix("SUCCU")
	v.AutomaticEnv()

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

	if cfg.JWTSecret == "" {
		cfg.JWTSecret = os.Getenv("JWT_SECRET")
		if cfg.JWTSecret == "" {
			cfg.JWTSecret = "change-me-in-production"
		}
	}

	return &cfg
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("addr", ":8080")
	v.SetDefault("mysql_dsn", "root:root@tcp(127.0.0.1:3306)/succucare?parseTime=true&charset=utf8mb4")
	v.SetDefault("upload_path", "./uploads")
	v.SetDefault("wechat_template_id", "")
	v.SetDefault("dev_login", false)
}
