package config

import (
	"flag"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `env:"ENV" env-default:"local"`
	StoragePath string `env:"STORAGEPATH" env-required:"true"`
	HTTPServer
}

type HTTPServer struct {
	Address     string        `env:"HTTP_SERVER_ADDRESS"`
	Timeout     time.Duration `env:"HTTP_SERVER_TIMEOUT"`
	IdleTimeout time.Duration `env:"HTTP_SERVER_IDLE_TIMEOUT"`
}

func Load(envPath string) (*Config, error) {
	var cfg Config
	if err := cleanenv.ReadConfig(envPath, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func ParseCfgPath() string {
	cfgPath := flag.String("config", "", "path to env file")
	flag.Parse()
	return *cfgPath
}
