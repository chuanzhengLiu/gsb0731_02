package config

import (
	"log"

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

	// DevLogin 开启后跳过微信 jscode2session，直接登录到固定测试账号（仅用于本地开发）。
	DevLogin bool `mapstructure:"dev_login"`
}

// 配置来源优先级：环境变量（SUCCU_* 前缀）> config.yaml（可选，仅本地开发）> 默认值。
// 敏感信息（mysql_dsn、jwt_secret、wechat_secret）一律走环境变量，不要写进任何提交进仓库的文件。
func Load() *Config {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetEnvPrefix("SUCCU")

	setDefaults(v)

	// 显式绑定环境变量，保证无默认值/无 yaml 配置的键也能被 Unmarshal 读到。
	for _, key := range []string{
		"addr", "mysql_dsn", "upload_path", "jwt_secret",
		"wechat_appid", "wechat_secret", "wechat_template_id", "dev_login",
	} {
		if err := v.BindEnv(key); err != nil {
			log.Fatalf("bind env for %s failed: %v", key, err)
		}
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("read config failed: %v", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("unmarshal config failed: %v", err)
	}

	// 敏感配置不做任何兜底，缺失直接拒绝启动，避免带着弱默认值上线。
	if cfg.MySQLDSN == "" {
		log.Fatal("mysql_dsn 未配置：请设置环境变量 SUCCU_MYSQL_DSN（或在本地 config.yaml 中配置）")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("jwt_secret 未配置：请设置环境变量 SUCCU_JWT_SECRET（或在本地 config.yaml 中配置）")
	}

	return &cfg
}

// 默认值只放不含任何敏感信息的项。
func setDefaults(v *viper.Viper) {
	v.SetDefault("addr", ":8080")
	v.SetDefault("upload_path", "./uploads")
	v.SetDefault("wechat_template_id", "")
	v.SetDefault("dev_login", false)
}
