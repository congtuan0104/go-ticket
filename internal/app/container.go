package app

import (
	"github.com/congtuan0104/go-ticket/internal/platform/config"
	"github.com/congtuan0104/go-ticket/internal/platform/logger"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Container struct {
	Config   config.Config
	Logger   *logger.LoggerZap
	Postgres *gorm.DB
	Redis    *redis.Client
	// Mongo         *mongo.Client
	// KafkaProducer *kafka.Writer
	// Elasticsearch *elasticsearch.Client
}

var App Container
