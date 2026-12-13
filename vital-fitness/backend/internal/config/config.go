package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/viper"
)

// Config 应用配置结构体
type Config struct {
	ServerPort string    `mapstructure:"SERVER_PORT"`
	Mode       string    `mapstructure:"MODE"`
	LogLevel   string    `mapstructure:"LOG_LEVEL"`
	Database   Database  `mapstructure:"DATABASE"`
	JWT        JWT       `mapstructure:"JWT"`
	WeChat     WeChat    `mapstructure:"WECHAT"`
	DashScope  DashScope `mapstructure:"DASHSCOPE"`
}

// Database 数据库配置
type Database struct {
	Host     string `mapstructure:"DB_HOST"`
	Port     string `mapstructure:"DB_PORT"`
	User     string `mapstructure:"DB_USER"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME"`
}

// JWT JWT配置
type JWT struct {
	Secret string `mapstructure:"JWT_SECRET"`
	Expire int    `mapstructure:"JWT_EXPIRE"`
}

// WeChat 微信小程序配置
type WeChat struct {
	AppID     string `mapstructure:"WX_APP_ID"`
	AppSecret string `mapstructure:"WX_APP_SECRET"`
}

// DashScope AI 模型配置
type DashScope struct {
	APIKey  string `mapstructure:"API_KEY"`
	Model   string `mapstructure:"MODEL"`
	BaseURL string `mapstructure:"BASE_URL"`
	Timeout int    `mapstructure:"TIMEOUT"`
}

// LoadConfig 加载配置
func LoadConfig() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath("../configs")
	viper.AddConfigPath("../../configs")

	// 设置默认值
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("MODE", "debug")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("DATABASE.DB_HOST", "localhost")
	viper.SetDefault("DATABASE.DB_PORT", "3306")
	viper.SetDefault("DATABASE.DB_USER", "root")
	viper.SetDefault("DATABASE.DB_NAME", "vital_fitness")
	viper.SetDefault("JWT.JWT_EXPIRE", 24)
	viper.SetDefault("DASHSCOPE.MODEL", "qwen-vl-plus")
	viper.SetDefault("DASHSCOPE.BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1")
	viper.SetDefault("DASHSCOPE.TIMEOUT", 15)

	// 读取配置文件（不存在也不报错，用默认值和环境变量）
	_ = viper.ReadInConfig()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		panic(fmt.Errorf("unable to decode into struct: %w", err))
	}

	// 环境变量覆盖（Docker 部署时使用）
	envOverride(&config.ServerPort, "SERVER_PORT")
	envOverride(&config.Mode, "MODE")
	envOverride(&config.LogLevel, "LOG_LEVEL")
	envOverride(&config.Database.Host, "DB_HOST")
	envOverride(&config.Database.Port, "DB_PORT")
	envOverride(&config.Database.User, "DB_USER")
	envOverride(&config.Database.Password, "DB_PASSWORD")
	envOverride(&config.Database.Name, "DB_NAME")
	envOverride(&config.JWT.Secret, "JWT_SECRET")
	envOverride(&config.WeChat.AppID, "WX_APP_ID")
	envOverride(&config.WeChat.AppSecret, "WX_APP_SECRET")
	envOverride(&config.DashScope.APIKey, "DASHSCOPE_API_KEY")
	envOverride(&config.DashScope.Model, "DASHSCOPE_MODEL")
	envOverride(&config.DashScope.BaseURL, "DASHSCOPE_BASE_URL")
	if v := os.Getenv("JWT_EXPIRE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			config.JWT.Expire = n
		}
	}
	if v := os.Getenv("DASHSCOPE_TIMEOUT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			config.DashScope.Timeout = n
		}
	}

	return &config
}

// Validate 检查关键安全配置，返回告警列表
func (c *Config) Validate() []string {
	var warnings []string
	if c.JWT.Secret == "" {
		warnings = append(warnings, "JWT_SECRET is empty; please configure a strong random secret")
	} else if c.Mode == "release" && c.JWT.Secret == "vital_fitness_secret_key" {
		warnings = append(warnings, "JWT_SECRET is using the insecure default value in release mode")
	}
	if c.WeChat.AppID == "" || c.WeChat.AppSecret == "" {
		warnings = append(warnings, "WX_APP_ID or WX_APP_SECRET is not configured; WeChat login will not work")
	}
	return warnings
}

func envOverride(target *string, key string) {
	if v := os.Getenv(key); v != "" {
		*target = v
	}
}
