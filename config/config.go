package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config структура содержит все настройки приложения
type Config struct {
	App       AppConfig
	HTTP      HTTPConfig
	Postgres  PostgresConfig
	Logger    LoggerConfig
	Redis     RedisConfig
	Translate DeeplConfig
}

// AppConfig содержит основные настройки приложения
type AppConfig struct {
	Name        string
	Environment string
	Languages   []string
}

// HTTPConfig содержит настройки HTTP сервера
type HTTPConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// PostgresConfig содержит настройки подключения к PostgreSQL
type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	Pool     PostgresPoolConfig
}

// PostgresPoolConfig содержит настройки пула соединений PostgreSQL
type PostgresPoolConfig struct {
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// LoggerConfig содержит настройки логирования
type LoggerConfig struct {
	Level      string
	Encoding   string
	OutputPath string
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	DB       int    `yaml:"db"`
	Password string `yaml:"password"`
}

type DeeplConfig struct {
	Key              string `mapstructure:"key"`
	MaxRequest       int    `mapstructure:"maxRequest"`
	WindowDurationMs int    `mapstructure:"windowDurationMs"`
	MaxBatchSize     int    `mapstructure:"maxBatchSize"`
}

// LoadConfig загружает конфигурацию из файла и переменных окружения
func LoadConfig(path string) (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	if path != "" {
		viper.AddConfigPath(path)
	}
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Автоматическое считывание переменных окружения
	viper.AutomaticEnv()
	viper.SetEnvPrefix("") // можно установить префикс, если нужно
	viper.BindEnv("postgres.host", "POSTGRES_HOST")
	viper.BindEnv("postgres.port", "POSTGRES_PORT")
	viper.BindEnv("postgres.user", "POSTGRES_USER")
	viper.BindEnv("postgres.password", "POSTGRES_PASSWORD")
	viper.BindEnv("postgres.dbname", "POSTGRES_DB")

	viper.BindEnv("redis.host", "REDIS_HOST")
	viper.BindEnv("redis.port", "REDIS_PORT")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("redis.db", "REDIS_DB")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении конфигурации: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("ошибка при разборе конфигурации: %w", err)
	}

	return &cfg, nil
}

// DSN возвращает строку подключения к PostgreSQL
func (p *PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.DBName, p.SSLMode)
}
