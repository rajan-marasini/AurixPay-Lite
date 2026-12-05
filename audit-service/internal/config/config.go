package config

import (
	"log"
	"strings"

	"github.com/caarlos0/env"
)

type Config struct {
	PORT string `env:"PORT" envDefault:"8001"`

	ENV_MODE string `env:"ENV_MODE" envDefault:"debug"`

	CORS_ALLOWED_ORIGINS string `env:"CORS_ALLOWED_ORIGINS" envDefault:"http://localhost:5173,http://localhost:8000"`

	DATABASE_URL string `env:"DATABASE_URL,required"`

	REDIS_URL string `env:"REDIS_URL" envDefault:"redis://localhost:6379/0"`

	JWT_SECRET string `env:"JWT_SECRET,required"`
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.ENV_MODE, "release") || strings.EqualFold(c.ENV_MODE, "production")
}

func Load() *Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		log.Fatal("[Error]: ", err.Error())
	}
	return &cfg
}
