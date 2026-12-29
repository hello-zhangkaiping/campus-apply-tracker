package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ServerAddr     string `yaml:"server_addr"`
	DBDSN          string `yaml:"db_dsn"`
	JWTSecret      string `yaml:"jwt_secret"`
	JWTExpireHours int    `yaml:"jwt_expire_hours"`
}

func Load(path string) (Config, error) {
	var cfg Config
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}
