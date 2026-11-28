package config

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
)

type HttpServer struct {
	Address string `yaml:"address" env-required:"true"`
}

type Config struct {
	Env         string     `yaml:"env" env-required:"true"`
	StoragePath string     `yaml:"storage_path"`
	HttpServer  HttpServer `yaml:"http_server" env-required:"true"`
}

func MustLoad() *Config {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configFlag := flag.String("config", "", "path to config file")
		flag.Parse()
		configPath = *configFlag
	}

	if configPath == "" {
		configPath = "config/local.yml"
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func loadConfig(configPath string) (*Config, error) {
	if _, err := os.Stat(configPath); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("config file does not exist: %s (set CONFIG_PATH or pass -config to choose another file)", configPath)
		}
		return nil, fmt.Errorf("cannot access config file %s: %w", configPath, err)
	}

	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		return nil, fmt.Errorf("cannot read config file %s: %w", configPath, err)
	}

	if strings.TrimSpace(cfg.Env) == "" {
		return nil, fmt.Errorf("config file %s: env is required", configPath)
	}
	if strings.TrimSpace(cfg.StoragePath) == "" {
		return nil, fmt.Errorf("config file %s: storage_path is required", configPath)
	}
	if strings.TrimSpace(cfg.HttpServer.Address) == "" {
		return nil, fmt.Errorf("config file %s: http_server.address is required", configPath)
	}
	return &cfg, nil
}
