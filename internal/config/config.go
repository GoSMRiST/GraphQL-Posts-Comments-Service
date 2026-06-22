package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

const (
	StorageMemory   = "memory"
	StoragePostgres = "postgres"
)

type Config struct {
	HostAddress string        `env:"HOST_ADDRESS"`
	ServTimeout time.Duration `env:"SERV_TIMEOUT"`

	StorageType string `env:"STORAGE_TYPE"`

	DBHost     string `env:"DB_HOST"`
	DBPort     string `env:"DB_PORT"`
	DBUser     string `env:"DB_USER"`
	DBPassword string `env:"DB_PASSWORD"`
	DBName     string `env:"DB_NAME"`

	LogLevel string `env:"LOG_LEVEL"`
}

func InitConfig() (*Config, error) {
	_ = godotenv.Load("internal/config/config.env")

	conf := Config{}

	if err := env.Parse(&conf); err != nil {
		return nil, err
	}

	if err := conf.validate(); err != nil {
		return nil, err
	}

	return &conf, nil
}

func (c *Config) validate() error {
	if c.StorageType == "" {
		c.StorageType = StorageMemory
	}

	if c.StorageType != StorageMemory && c.StorageType != StoragePostgres {
		return fmt.Errorf("config: STORAGE_TYPE must be %q or %q, got %q", StorageMemory, StoragePostgres, c.StorageType)
	}

	required := map[string]string{
		"HOST_ADDRESS": c.HostAddress,
	}

	if c.StorageType == StoragePostgres {
		required["DB_HOST"] = c.DBHost
		required["DB_PORT"] = c.DBPort
		required["DB_USER"] = c.DBUser
		required["DB_PASSWORD"] = c.DBPassword
		required["DB_NAME"] = c.DBName
	}

	for key, val := range required {
		if val == "" {
			return fmt.Errorf("config: %s is required", key)
		}
	}

	if c.ServTimeout == 0 {
		c.ServTimeout = 5 * time.Second
	}

	return nil
}
