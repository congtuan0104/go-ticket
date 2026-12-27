package app

import (
	"context"
	"fmt"
	"time"

	"github.com/congtuan0104/go-ticket/internal/infrastructure/database"
	"github.com/congtuan0104/go-ticket/internal/platform/config"
	"github.com/congtuan0104/go-ticket/internal/platform/logger"
)

func Bootstrap(ctx context.Context) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	App.Config = cfg

	InitLogger()

	if err := InitPostgres(ctx); err != nil {
		return err
	}

	// if err := InitRedis(ctx); err != nil {
	//     return err
	// }

	// if err := InitMongo(ctx); err != nil {
	//     return err
	// }

	// if err := InitKafka(ctx); err != nil {
	//     return err
	// }

	// if err := InitElasticsearch(ctx); err != nil {
	//     return err
	// }

	return nil
}

func InitLogger() {
	logger := logger.NewLogger(App.Config.Logger)
	App.Logger = logger
}

func InitPostgres() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.NewPostgres(ctx, App.Config.Database)
	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}
	App.Postgres = db
	return nil
}
