package config

import (
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds all application configuration.
type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Postgres PostgresConfig
	JWT      JWTConfig
	Worker   WorkerConfig
	Crypto   CryptoConfig
}

// AppConfig holds general application settings.
type AppConfig struct {
	Env      string `yaml:"env"       env:"APP_ENV"    env-default:"development"`
	LogLevel string `yaml:"log_level" env:"LOG_LEVEL"  env-default:"info"`
}

// HTTPConfig holds HTTP server settings.
type HTTPConfig struct {
	Host         string        `yaml:"host"          env:"HTTP_HOST"          env-default:"0.0.0.0"`
	Port         int           `yaml:"port"          env:"HTTP_PORT"          env-default:"8080"`
	ReadTimeout  time.Duration `yaml:"read_timeout"  env:"HTTP_READ_TIMEOUT"  env-default:"10s"`
	WriteTimeout time.Duration `yaml:"write_timeout" env:"HTTP_WRITE_TIMEOUT" env-default:"30s"`
}

// PostgresConfig holds PostgreSQL connection settings.
type PostgresConfig struct {
	DSN          string `env:"POSTGRES_DSN"    env-required:"true"`
	MaxOpenConns int    `yaml:"max_open_conns" env:"PG_MAX_OPEN_CONNS" env-default:"25"`
	MaxIdleConns int    `yaml:"max_idle_conns" env:"PG_MAX_IDLE_CONNS" env-default:"5"`
}

// JWTConfig holds JWT token settings.
type JWTConfig struct {
	Secret          string        `env:"JWT_SECRET"           env-required:"true"`
	AccessTokenTTL  time.Duration `yaml:"access_token_ttl"  env:"JWT_ACCESS_TTL"  env-default:"24h"`
	RefreshTokenTTL time.Duration `yaml:"refresh_token_ttl" env:"JWT_REFRESH_TTL" env-default:"720h"`
}

// WorkerConfig holds background worker settings.
type WorkerConfig struct {
	TasteProfileCron  string `yaml:"taste_profile_cron"  env:"WORKER_TASTE_PROFILE_CRON"  env-default:"0 3 * * *"`
	FeedbackCheckCron string `yaml:"feedback_check_cron" env:"WORKER_FEEDBACK_CHECK_CRON" env-default:"*/15 * * * *"`
}

// CryptoConfig holds encryption settings for sensitive data (e.g. LLM API keys).
type CryptoConfig struct {
	EncryptionKey string `env:"ENCRYPTION_KEY" env-required:"true"`
}

// Load reads configuration from environment variables and an optional YAML file.
func Load(cfgPath string) (*Config, error) {
	cfg := &Config{}

	if cfgPath != "" {
		if err := cleanenv.ReadConfig(cfgPath, cfg); err != nil {
			return nil, err
		}
	} else {
		if err := cleanenv.ReadEnv(cfg); err != nil {
			return nil, err
		}
	}

	return cfg, nil
}
