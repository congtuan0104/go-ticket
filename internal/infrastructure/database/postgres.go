package database

import (
	"context"
	"fmt"
	"net"
	"net/url"

	"github.com/congtuan0104/go-ticket/internal/platform/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgres(ctx context.Context, cfg config.DatabaseConfig) (*gorm.DB, error) {
	if cfg.MaxConns <= 0 || cfg.MaxIdleConns < 0 || cfg.MaxIdleConns > cfg.MaxConns {
		return nil, fmt.Errorf("invalid postgres connection pool limits")
	}
	dsn := url.URL{
		Scheme:   "postgres",
		Host:     net.JoinHostPort(cfg.Host, cfg.Port),
		User:     url.UserPassword(cfg.Username, cfg.Password),
		Path:     "/" + cfg.Name,
		RawQuery: url.Values{"sslmode": {cfg.SSLMode}}.Encode(),
	}
	db, err := gorm.Open(postgres.Open(dsn.String()), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	pool.SetMaxOpenConns(int(cfg.MaxConns))
	pool.SetMaxIdleConns(int(cfg.MaxIdleConns))
	pool.SetConnMaxLifetime(cfg.MaxConnLifetimeDuration())
	pool.SetConnMaxIdleTime(cfg.MaxConnIdleTimeDuration())
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return db, nil
}
