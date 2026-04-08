package config

import (
    "github.com/spf13/viper"
    "log"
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
    viper.AddConfigPath("configs")

    if err := viper.ReadInConfig(); err != nil {
        log.Fatal("读取配置失败:", err)
    }

    AppConfig = &Config{}
    if err := viper.Unmarshal(AppConfig); err != nil {
        log.Fatal("解析配置失败:", err)
    }
}