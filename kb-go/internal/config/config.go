package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port int `mapstructure:"port"`
	}
	DB struct {
		DSN string `mapstructure:"dsn"`
	}
}

var AppConfig *Config

func Load() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("db.dsn", "file:kb.db?cache=shared&mode=rwc")
	viper.AddConfigPath(".")
	viper.AddConfigPath("internal/config")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("failed to read config: %v", err)
	}

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		log.Fatal("解析配置失败:", err)
	}
}
