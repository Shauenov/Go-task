package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	App      App      `yaml:"app"`
	JWT      JWT      `yaml:"jwt"`
	Jaeger   Jaeger   `yaml:"jaeger"`
	Postgres Postgres `yaml:"postgres"`
}

type App struct {
	Name    string `yaml:"name" env-default:"subscription-service"`
	Version string `yaml:"version" env-default:"1.0.0"`
	Port    string `yaml:"port" env-default:"8080"`
}

type Jaeger struct {
	URL string `yaml:"url" env:"JAEGER_URL" env-default:"http://localhost:14268/api/traces"`
}

type JWT struct {
	Secret string        `yaml:"secret" env:"JWT_SECRET" env-required:"true"`
	Expiry time.Duration `yaml:"expiry" env-default:"24h"`
}

type Postgres struct {
	PoolMax      int           `yaml:"pool_max" env-default:"2"`
	ConnAttempts int           `yaml:"conn_attempts" env-default:"10"`
	ConnTimeout  time.Duration `yaml:"conn_timeout" env-default:"5s"`
	URL          string        `yaml:"url" env-required:"true" env:"PG_URL"`
}

func NewConfig() (*Config, error) {
	cfg := &Config{}

	err := cleanenv.ReadConfig("./config.yml", cfg)
	if err != nil {
		if _, err := os.Stat("./config.yml"); os.IsNotExist(err) {
			log.Println("config file not found, reading from environment variables")
			err = cleanenv.ReadEnv(cfg)
			if err != nil {
				return nil, err
			}
			return cfg, nil
		}
		return nil, err
	}

	err = cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
