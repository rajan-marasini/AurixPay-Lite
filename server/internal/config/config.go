package config

import (
	"log"

	"github.com/caarlos0/env"
)

type Config struct {
	PORT string `env:"PORT,required" envDefault:"8000"`

	ENV_MODE string `env:"ENV_MODE,required" envDefault:"development"`

	DATABASE_URL string `env:"DATABASE_URL"`
}

func Load() *Config {
	var cfg Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatal("[Error]: ", err.Error())
	}
	return &cfg
}
