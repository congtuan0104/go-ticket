package config

type Config struct {
	App      AppConfig      `koanf:"app"`
	HTTP     HTTPConfig     `koanf:"http"`
	Logger   LoggerConfig   `koanf:"logger"`
	Database DatabaseConfig `koanf:"database"`
	Redis    RedisConfig    `koanf:"redis"`
	Kafka    KafkaConfig    `koanf:"kafka"`
}

type AppConfig struct {
	Name    string `koanf:"name"`
	Env     string `koanf:"env"`
	Port    string `koanf:"port"`
	Version string `koanf:"version"`
}

type HTTPConfig struct {
	ReadTimeout     string `koanf:"read_timeout"`
	WriteTimeout    string `koanf:"write_timeout"`
	IdleTimeout     string `koanf:"idle_timeout"`
	ShutdownTimeout string `koanf:"shutdown_timeout"`
}

type LoggerConfig struct {
	LogLevel    string `koanf:"log_level"`
	Encoding    string `koanf:"encoding"`
	FileLogName string `koanf:"file_log_name"`
	MaxSize     int    `koanf:"max_size"`
	MaxBackups  int    `koanf:"max_backups"`
	MaxAge      int    `koanf:"max_age"`
	Compress    bool   `koanf:"compress"`
}

type DatabaseConfig struct {
	Driver          string `koanf:"driver"`
	Host            string `koanf:"host"`
	Port            string `koanf:"port"`
	Username        string `koanf:"username"`
	Password        string `koanf:"password"`
	Name            string `koanf:"name"`
	SSLMode         string `koanf:"ssl_mode"`
	MaxConns        int32  `koanf:"max_conns"`
	MaxIdleConns    int32  `koanf:"max_idle_conns"`
	MaxConnLifetime string `koanf:"max_conn_lifetime"`
	MaxConnIdleTime string `koanf:"max_conn_idle_time"`
}

type RedisConfig struct {
	Host     string `koanf:"host"`
	Port     string `koanf:"port"`
	Password string `koanf:"password"`
	DB       int    `koanf:"db"`
}

type KafkaConfig struct {
	Brokers       []string `koanf:"brokers"`
	ConsumerGroup string   `koanf:"consumer_group"`
}
