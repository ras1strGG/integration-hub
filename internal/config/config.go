package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-playground/validator"
	"github.com/joho/godotenv"
)

type Config struct {
	Env             string        `env:"APP_ENV" envDefault:"development" validate:"oneof=development production test"`
	HTTPPort        int           `env:"HTTP_PORT" envDefault:"8080" validate:"min=1,max=65535"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	IdleTimeout     time.Duration `env:"IDLE_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"5s" validate:"required,gt=0"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to load .env file: %w", err)
		}
	}

	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		var valErrs validator.ValidationErrors
		if errors.As(err, &valErrs) {
			var e []error
			var b strings.Builder
			b.WriteString("config validation failed:")
			for _, fe := range valErrs {
				rule := fe.Tag()
				if fe.Param() != "" {
					rule = fmt.Sprintf("%s=%s", fe.Tag(), fe.Param())
				}

				_, _ = fmt.Fprintf(&b, "\n- %s: value %v violates %s", fe.Field(), fe.Value(), rule)
				e = append(e, errors.New(b.String()))
			}
			return nil, errors.Join(e...)
		}

		return nil, fmt.Errorf("failed to validate config: %w", err)
	}

	return &cfg, nil
}
