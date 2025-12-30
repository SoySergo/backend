package config

import (
	"fmt"
	"os"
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
	Auth      AuthConfig
	WSApi     WSApiConfig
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

// WSApi содержит настройки для ws
type WSApiConfig struct {
	ApiKey   string
	Endpoint string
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
	Key              string
	MaxRequest       int
	WindowDurationMs int
	MaxBatchSize     int
}

type AuthConfig struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	JwtSecret       string
	GoogleClientID  string
	FacebookAppID   string
}

var Languages []string

// LoadConfig загружает конфигурацию из файла и переменных окружения
func LoadConfig(path string) (*Config, error) {
	fmt.Printf("Read config")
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

	// viper.BindEnv("deepl.key", "DEEPL_API_KEY")
	viper.BindEnv("translate.key", "DEEPL_API_KEY")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("ошибка при чтении конфигурации: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("ошибка при разборе конфигурации: %w", err)
	}

	cfg.Auth.JwtSecret = os.ExpandEnv(cfg.Auth.JwtSecret)
	cfg.Auth.GoogleClientID = os.ExpandEnv(cfg.Auth.GoogleClientID)
	cfg.Auth.FacebookAppID = os.ExpandEnv(cfg.Auth.FacebookAppID)

	cfg.WSApi.ApiKey = os.ExpandEnv(cfg.WSApi.ApiKey)
	cfg.WSApi.Endpoint = os.ExpandEnv(cfg.WSApi.Endpoint)
	fmt.Printf("WSApiKey: %s,\nWSApiEndpoint: %s", cfg.WSApi.ApiKey, cfg.WSApi.Endpoint)

	if deeplKey := os.Getenv("DEEPL_API_KEY"); deeplKey != "" {
		cfg.Translate.Key = deeplKey
		fmt.Println("DEEPL_API_KEY установлен из переменной окружения")
	}

	// Отладочная информация о прочитанной конфигурации
	fmt.Printf("Environment: %s\n", cfg.App.Environment)
	fmt.Printf("DeepL API Key present: %t\n", cfg.Translate.Key != "")
	fmt.Printf("Auth config: %v", cfg.Auth)

	Languages = cfg.App.Languages
	for _, v := range Languages {
		fmt.Printf("Languages: %s\n", v)
	}

	// Автоопределение режима работы (Docker или локальное окружение)
	adjustConfigForEnvironment(&cfg)

	return &cfg, nil
}

// DSN возвращает строку подключения к PostgreSQL
func (p *PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.DBName, p.SSLMode)
}

// adjustConfigForEnvironment настраивает конфигурацию в зависимости от окружения
func adjustConfigForEnvironment(cfg *Config) {
	// Проверяем, запущены ли мы в Docker или локально
	inDocker := os.Getenv("IN_DOCKER") == "true"

	// Если мы не в Docker и настроены хосты для Docker, меняем их на локальные
	if !inDocker {
		// Для Redis
		if cfg.Redis.Host == "redis" {
			fmt.Println("Настраиваем Redis для локального запуска")
			cfg.Redis.Host = "localhost"
		}

		// Для PostgreSQL, если установлен хост из Docker
		pgHost := os.Getenv("POSTGRES_HOST")
		if pgHost == "" && cfg.Postgres.Host == "${POSTGRES_HOST}" {
			fmt.Println("Настраиваем PostgreSQL для локального запуска")
			cfg.Postgres.Host = "localhost"

			// Если не установлены другие переменные окружения для PostgreSQL, используем значения по умолчанию
			if cfg.Postgres.Port == "${POSTGRES_PORT}" {
				cfg.Postgres.Port = "5432"
			}
			if cfg.Postgres.User == "${POSTGRES_USER}" {
				cfg.Postgres.User = "postgres"
			}
			if cfg.Postgres.Password == "${POSTGRES_PASSWORD}" {
				cfg.Postgres.Password = "postgres"
			}
			if cfg.Postgres.DBName == "${POSTGRES_DB}" {
				cfg.Postgres.DBName = "postgres"
			}
		}

		// Проверяем DeepL API Key
		if cfg.Translate.Key == "${DEEPL_API_KEY}" {
			deeplKey := os.Getenv("DEEPL_API_KEY")
			if deeplKey == "" {
				fmt.Println("ВНИМАНИЕ: DEEPL_API_KEY не установлен в переменных окружения")
			} else {
				cfg.Translate.Key = deeplKey
				fmt.Println("DeepL API Key успешно загружен из переменных окружения")
			}
		}
	}
}
