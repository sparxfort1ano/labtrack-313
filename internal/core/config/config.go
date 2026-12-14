package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/sparxfort1ano/labtrack-313/internal/core/logger"
	"github.com/sparxfort1ano/labtrack-313/internal/core/repository/postgres"
	"github.com/sparxfort1ano/labtrack-313/internal/core/transport/http/server"
)

type Config struct {
	TimeZone       *time.Location  `env:"TIME_ZONE" envDefault:"Europe/Moscow"`
	SeedOnStart    bool            `env:"SEED_ON_START" envDefault:"true"`
	HTTPConfig     server.Config   `envPrefix:"HTTP_"`
	LoggerConfig   logger.Config   `envPrefix:"LOGGER_"`
	PostgresConfig postgres.Config `envPrefix:"POSTGRES_"`
}

func NewConfigMust() Config {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		panic(fmt.Errorf("parse config: %w", err))
	}
	return cfg
}
