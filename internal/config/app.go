package config

import (
	"flag"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Config
// Основная конфигурационная структура, поле Config.Address отвечают за адрес запуска приложения
// Config.DatabaseUri за строку с данными для подключения к базе
// Config.AccrualSystemAddress адрес системы расчёта начислений
type Config struct {
	Address              string `env:"RUN_ADDRESS"`
	AccrualSystemAddress string `env:"ACCRUAL_SYSTEM_ADDRESS"`
	JWTSecretKey         string `env:"JWT_SECRET_KEY"`
	HashSecretKey        string `env:"HASH_SECRET_KEY"`
	Database             *DatabaseConfig
}

type DatabaseConfig struct {
	URI string `env:"DATABASE_URI"`
}

// ParseAppOptions парсит входящие параметры энва, и входящие аргументы запустившие процесс
func ParseAppOptions(environment []string, arguments []string) (*Config, error) {
	cfg := &Config{
		Address:              ":8080",
		AccrualSystemAddress: "localhost",
		JWTSecretKey:         "",
		HashSecretKey:        "",
		Database: &DatabaseConfig{
			URI: "user=user password=password dbname=gophemart sslmode=disable host=localhost port=5433",
		},
	}

	fs := flag.NewFlagSet("", flag.ContinueOnError)
	fs.StringVar(&cfg.Address, "a", cfg.Address, "run server address")
	fs.StringVar(&cfg.Database.URI, "d", cfg.Database.URI, "")
	fs.StringVar(&cfg.AccrualSystemAddress, "r", cfg.AccrualSystemAddress, "")
	fs.StringVar(&cfg.JWTSecretKey, "s", cfg.JWTSecretKey, "")
	fs.StringVar(&cfg.HashSecretKey, "h", cfg.HashSecretKey, "")

	err := fs.Parse(arguments)
	if err != nil {
		return nil, err
	}

	err = env.ParseWithOptions(cfg, env.Options{
		Environment: toMap(environment),
	})
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func toMap(env []string) map[string]string {
	r := map[string]string{}
	for _, e := range env {
		p := strings.SplitN(e, "=", 2)
		if len(p) == 2 {
			r[p[0]] = p[1]
		}
	}
	return r
}
