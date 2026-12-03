package config

import (
	"log"

	"github.com/caarlos0/env"
)

type Config struct {
	PORT string `env:"PORT,required" envDefault:"8000"`

	DATABASE_URL string `env:"DATABASE_URL,required"`
}

func Load() *Config {
	var cfg Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatal("[Error]: ", err.Error())
	}
	return &cfg
}
