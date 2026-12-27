package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func LoadConfig() (Config, error) {
	k := koanf.New(".")

	// 1. Load default configuration.
	if err := k.Load(
		file.Provider("env/config.yaml"),
		yaml.Parser(),
	); err != nil {
		return Config{}, fmt.Errorf("load default config: %w", err)
	}

	// 2. Load environment profile.
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "dev"
	}

	profilePath := fmt.Sprintf(
		"env/config.%s.yaml",
		appEnv,
	)

	if _, err := os.Stat(profilePath); err == nil {
		if err := k.Load(
			file.Provider(profilePath),
			yaml.Parser(),
		); err != nil {
			return Config{}, fmt.Errorf(
				"load profile config: %w",
				err,
			)
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("check profile config: %w", err)
	}

	// 3. Override with environment variables.
	err := k.Load(
		env.Provider(
			"GOTICKET_",
			".",
			func(s string) string {
				key := strings.TrimPrefix(s, "GOTICKET_")
				key = strings.ReplaceAll(key, "__", ".")
				return strings.ToLower(key)
			},
		),
		nil,
	)
	if err != nil {
		return Config{}, fmt.Errorf("load environment variables: %w", err)
	}

	// 4. Unmarshal into Config struct.
	var cfg Config

	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	// 5. Validate and parse durations.
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	durations := map[string]string{
		"http.read_timeout":           c.HTTP.ReadTimeout,
		"http.write_timeout":          c.HTTP.WriteTimeout,
		"http.idle_timeout":           c.HTTP.IdleTimeout,
		"http.shutdown_timeout":       c.HTTP.ShutdownTimeout,
		"database.max_conn_lifetime":  c.Database.MaxConnLifetime,
		"database.max_conn_idle_time": c.Database.MaxConnIdleTime,
	}

	for key, value := range durations {
		if _, err := time.ParseDuration(value); err != nil {
			return fmt.Errorf(
				"invalid configuration %s: %w",
				key,
				err,
			)
		}
	}

	if c.App.Port == "" {
		return fmt.Errorf("app.port is required")
	}

	if c.Database.Host == "" || c.Database.Name == "" {
		return fmt.Errorf("database host and name are required")
	}

	return nil
}
