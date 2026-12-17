package config

import (
	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath("./internal/config")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	if err := v.BindEnv("server.addr", "EBID_SERVER_ADDR"); err != nil {
		return nil, err
	}
	if err := v.BindEnv("mysql.dsn", "EBID_MYSQL_DSN"); err != nil {
		return nil, err
	}
	if err := v.BindEnv("redis.addr", "EBID_REDIS_ADDR"); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
