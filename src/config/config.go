package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string         `yaml:"env"     env-default:"local"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
	Host        string        `yaml:"host"`
	Port        int           `yaml:"port"`
	Timeout     time.Duration `yaml:"timeout"      env-default:"5s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
}

type DatabaseConfig struct {
	Host             string        `yaml:"host"            env:"DATABASE_HOST"     env-required:"true"`
	Port             int           `yaml:"port"            env-default:"5432"`
	User             string        `yaml:"user"            env:"DATABASE_USER"     env-required:"true"`
	Password         string        `yaml:"password"        env:"DATABASE_PASSWORD" env-required:"true"`
	DBName           string        `yaml:"dbname"          env-required:"true"`
	SSLMode          string        `yaml:"sslmode"         env-default:"disable"`
	ConnectTimeout   time.Duration `yaml:"connect_timeout" env-required:"true"`
	OperationTimeout time.Duration `yaml:"operation_timeout" env-required:"true"`
}

func LoadConfig() (Config, error) {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		return Config{}, fmt.Errorf("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return Config{}, fmt.Errorf("config file does not exist: %s", configPath)
	}

	var config Config
	if err := cleanenv.ReadConfig(configPath, &config); err != nil {
		return Config{}, fmt.Errorf("read config file: %w", err)
	}

	return config, nil
}

func MustLoadConfig() Config {
	config, err := LoadConfig()
	if err != nil {
		err = fmt.Errorf("load config: %w", err)
		panic(err)
	}

	return config
}
