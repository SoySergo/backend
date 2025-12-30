package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/SoySergo/backend/config"
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/logger"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/SoySergo/backend/internal/middlewares"
	"github.com/SoySergo/backend/internal/modules"
	"github.com/SoySergo/backend/pkg/idgen"

	lRedis "github.com/SoySergo/backend/internal/redis"
	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/valyala/fasthttp/fasthttpadaptor"
	"go.uber.org/zap"
)

// App представляет собой основную структуру приложения
type App struct {
	config         *config.Config
	logger         *zap.Logger
	fiber          *fiber.App
	db             *database.PostgresDB
	redis          *redis.Client
	AuthMiddleware *middlewares.AuthMiddleware
	JwtService     jwtUtils.JWTService
	modules        []modules.WorkerModule
	cancelFunc     context.CancelFunc
}

func New(configPath string) (*App, error) {
	// Загрузка конфигурации
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("ошибка при загрузке конфигурации: %w", err)
	}

	// Инициализация логгера
	log, err := logger.NewLogger(&cfg.Logger, cfg.App.Environment)
	if err != nil {
		return nil, fmt.Errorf("ошибка при инициализации логгера: %w", err)
	}

	log.Info("Инициализация приложения",
		zap.String("name", cfg.App.Name),
		zap.String("environment", cfg.App.Environment))

	// Инициализация Fiber
	app := fiber.New(fiber.Config{
		AppName:               cfg.App.Name,
		ReadTimeout:           cfg.HTTP.ReadTimeout,
		WriteTimeout:          cfg.HTTP.WriteTimeout,
		IdleTimeout:           cfg.HTTP.IdleTimeout,
		DisableStartupMessage: true,
		ErrorHandler:          middlewares.ErrorHandler(log),
	})

	jwtService := jwtUtils.NewJWTService(
		cfg.Auth.JwtSecret,
		cfg.Auth.AccessTokenTTL,
		cfg.Auth.RefreshTokenTTL,
		log,
	)

	app.Group("/api/v1")

	authMiddleware := middlewares.NewAuthMiddleware(jwtService, log)

	// Добавление middleware
	app.Use(cors.New())
	app.Use(recover.New())
	app.Use(middlewares.ContextInjector())
	app.Use(authMiddleware.OptionalAuth())
	app.Use(fiberLogger.New(fiberLogger.Config{
		Format: "${time} | ${status} | ${latency} | ${method} ${path} | ${userID} | ${requestID}\n",
		CustomTags: map[string]fiberLogger.LogFunc{
			"userID": func(output fiberLogger.Buffer, c *fiber.Ctx, data *fiberLogger.Data, extraParam string) (int, error) {
				uid := c.Locals("user_id")
				if uid != nil {
					return output.WriteString(strconv.Itoa(uid.(int)))
				}

				return output.WriteString("Unauthorized")

			},
			"requestID": func(output fiberLogger.Buffer, c *fiber.Ctx, data *fiberLogger.Data, extraParam string) (int, error) {
				rid, ok := c.Locals("request_id").(string)
				if !ok {
					return output.WriteString("-")
				}
				return output.WriteString(rid)
			},
		},
	}))

	app.Use(metrics.RequestMetricsMiddleware())

	return &App{
		config:         cfg,
		logger:         log,
		fiber:          app,
		AuthMiddleware: authMiddleware,
		JwtService:     jwtService,
	}, nil
}

func (a *App) GetConfig() *config.Config {
	return a.config
}

// Run запускает приложение
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelFunc = cancel

	// Инициализация для генератора id
	idgen.InitSonyflake(1)

	// Подключение к базе данных
	db, err := a.setupDatabase(ctx)
	if err != nil {
		return err
	}
	a.db = db

	redisClient := lRedis.InitRedis(ctx, &a.config.Redis)
	if err != nil {
		a.logger.Fatal("Не запустился Redis",
			zap.String("address",
				fmt.Sprintf("%s:%d", a.config.Redis.Host, a.config.Redis.Port)),
			zap.Error(err))
	}
	a.redis = redisClient

	// Инициализация переводчика
	translator, err := a.setupTranslator()
	if err != nil {
		return err
	}

	// Инициация валидатора для языка
	utils.InitLanguageValidator(a.config)

	// Подключаем модули
	a.modules = modules.RegisterModules(
		ctx,
		a.fiber,
		a.config,
		db,
		redisClient,
		a.logger,
		translator,
		a.AuthMiddleware,
		a.JwtService,
		a.config.Auth.GoogleClientID,
		a.config.Auth.FacebookAppID,
	)

	a.fiber.Get("/", func(c *fiber.Ctx) error {
		start := time.Now()
		mess := c.SendString("hello world")
		metrics.ObserveDBQuery("test", time.Since(start), err)

		return mess
	})
	// Метрики Prometheus
	a.setupMetrics()

	// Запуск HTTP сервера
	serverShutdown := make(chan struct{})
	go a.startHTTPServer(serverShutdown)

	// Обработка сигналов для корректного завершения работы
	return a.waitForShutdown(serverShutdown)
}

// setupDatabase настраивает соединение с базой данных
func (a *App) setupDatabase(ctx context.Context) (*database.PostgresDB, error) {
	a.logger.Info("Настройка подключения к базе данных PostgreSQL")

	db, err := database.NewPostgresDB(ctx, &a.config.Postgres, a.logger)
	if err != nil {
		a.logger.Error("Не удалось подключиться к базе данных", zap.Error(err))
		return nil, fmt.Errorf("ошибка подключения к базе данных: %w", err)
	}

	return db, nil
}

// setupTranslator инициализирует переводчик
func (a *App) setupTranslator() (*translator.Translator, error) {
	if a.config.Translate.Key == "" {
		a.logger.Warn("DeepL API Key не установлен, функция переводов будет недоступна")
		// Возвращаем nil без ошибки, чтобы приложение могло работать без переводчика
		return nil, nil
	}

	a.logger.Info("Инициализация переводчика DeepL",
		zap.Int("maxRequest", a.config.Translate.MaxRequest),
		zap.Int("windowDurationMs", a.config.Translate.WindowDurationMs),
		zap.Int("maxBatchSize", a.config.Translate.MaxBatchSize),
		zap.Strings("languages", a.config.App.Languages))

	t, err := translator.New(translator.Options{
		APIKey:    a.config.Translate.Key,
		Languages: a.config.App.Languages,
		// Добавляем другие параметры для переводчика
		// MaxRequest:       a.config.Translate.MaxRequest,
		// WindowDurationMs: a.config.Translate.WindowDurationMs,
		// MaxBatchSize:     a.config.Translate.MaxBatchSize,
	})

	if err != nil {
		a.logger.Error("Не удалось инициализировать переводчик", zap.Error(err))
		return nil, fmt.Errorf("ошибка инициализации переводчика: %w", err)
	}

	a.logger.Info("Переводчик DeepL успешно инициализирован")
	return t, nil
}

// setupMetrics настраивает эндпоинт для метрик Prometheus
func (a *App) setupMetrics() {
	promHandler := fasthttpadaptor.NewFastHTTPHandler(promhttp.Handler())

	a.fiber.Get("/metrics", func(c *fiber.Ctx) error {
		a.logger.Debug("Запрос метрик Prometheus")
		promHandler(c.Context())
		return nil
	})

	a.logger.Info("Эндпоинт метрик Prometheus настроен по пути /metrics")
}

// startHTTPServer запускает HTTP сервер
func (a *App) startHTTPServer(shutdown chan struct{}) {
	addr := fmt.Sprintf("%s:%s", a.config.HTTP.Host, a.config.HTTP.Port)
	a.logger.Info("Запуск HTTP сервера", zap.String("addr", addr))

	// Запуск сервера
	if err := a.fiber.Listen(addr); err != nil {
		a.logger.Error("Ошибка при запуске HTTP сервера", zap.Error(err))
		close(shutdown)
	}
}

// waitForShutdown ожидает сигналы завершения работы
func (a *App) waitForShutdown(serverShutdown chan struct{}) error {
	// Канал для обработки сигналов операционной системы
	sigint := make(chan os.Signal, 1)
	signal.Notify(sigint, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Ожидание сигнала завершения от сервера или ОС
	select {
	case <-serverShutdown:
		a.logger.Error("Сервер завершил работу с ошибкой")
	case sig := <-sigint:
		a.logger.Info("Получен сигнал завершения работы", zap.String("signal", sig.String()))
	}

	// Корректное завершение работы
	return a.Shutdown()
}

// Shutdown корректно завершает работу приложения
func (a *App) Shutdown() error {
	a.logger.Info("Начало корректного завершения работы приложения")

	// Сигнализируем всем, кто использует контекст
	if a.cancelFunc != nil {
		a.cancelFunc()
	}

	// Завершение воркер-модулей
	for _, m := range a.modules {
		m.Stop()
	}

	// Завершаем работу HTTP сервера с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a.logger.Info("Завершение работы HTTP сервера")
	if err := a.fiber.ShutdownWithContext(ctx); err != nil {
		a.logger.Error("Ошибка при завершении работы HTTP сервера", zap.Error(err))
	}

	// Закрываем соединение с базой данных
	if a.db != nil {
		a.logger.Info("Закрытие соединения с базой данных")
		a.db.Close()
	}

	a.logger.Info("Приложение успешно завершило работу")
	return nil
}
