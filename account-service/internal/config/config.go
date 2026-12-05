package config

import (
	"log"
	"strings"

	"github.com/caarlos0/env"
)

type Config struct {
	PORT string `env:"PORT,required" envDefault:"8000"`

	ENV_MODE string `env:"ENV_MODE" envDefault:"debug"`

	CORS_ALLOWED_ORIGINS string `env:"CORS_ALLOWED_ORIGINS" envDefault:"http://localhost:5173"`

	DATABASE_URL string `env:"DATABASE_URL,required"`

	REDIS_URL string `env:"REDIS_URL" envDefault:"redis://localhost:6379/0"`

	OPENSEARCH_URL      string `env:"OPENSEARCH_URL" envDefault:"http://localhost:9200"`
	OPENSEARCH_USERNAME string `env:"OPENSEARCH_USERNAME"`
	OPENSEARCH_PASSWORD string `env:"OPENSEARCH_PASSWORD"`

	JWT_SECRET string `env:"JWT_SECRET,required"`
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.ENV_MODE, "release") || strings.EqualFold(c.ENV_MODE, "production")
}

func Load() *Config {
	var cfg Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatal("[Error]: ", err.Error())
	}
	return &cfg
}
