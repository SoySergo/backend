package database

import (
	"context"
	"fmt"
	"time"

	"github.com/SoySergo/backend/config"
	"github.com/SoySergo/backend/internal/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// PostgresDB представляет собой клиент PostgreSQL
type PostgresDB struct {
	Pool   *pgxpool.Pool
	Config *config.PostgresConfig
	Logger *zap.Logger
}

// NewPostgresDB создает новое подключение к PostgreSQL
func NewPostgresDB(ctx context.Context, cfg *config.PostgresConfig, logger *zap.Logger) (*PostgresDB, error) {
	logger.Info("Подключение к PostgreSQL",
		zap.String("host", cfg.Host),
		zap.String("port", cfg.Port),
		zap.String("database", cfg.DBName),
		zap.String("user", cfg.User))

	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, errors.NewDatabaseError(err, "ошибка при парсинге DSN для PostgreSQL")
	}

	// Настройка пула соединений
	poolConfig.MaxConns = int32(cfg.Pool.MaxOpenConns)
	poolConfig.MinConns = int32(cfg.Pool.MaxIdleConns)
	poolConfig.MaxConnLifetime = cfg.Pool.ConnMaxLifetime
	poolConfig.MaxConnIdleTime = cfg.Pool.ConnMaxIdleTime

	// Попытка подключения с повторами
	var pool *pgxpool.Pool
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
		if err == nil {
			break
		}

		retryAfter := time.Duration(i+1) * time.Second
		logger.Warn("Не удалось подключиться к PostgreSQL, повторная попытка...",
			zap.String("error", err.Error()),
			zap.Duration("retry_after", retryAfter))
		time.Sleep(retryAfter)
	}

	if err != nil {
		return nil, errors.NewDatabaseError(err, "не удалось подключиться к PostgreSQL после нескольких попыток")
	}

	// Проверка соединения
	if err := pool.Ping(ctx); err != nil {
		return nil, errors.NewDatabaseError(err, "ошибка при проверке соединения с PostgreSQL")
	}

	logger.Info("Успешное подключение к PostgreSQL")

	return &PostgresDB{
		Pool:   pool,
		Config: cfg,
		Logger: logger,
	}, nil
}

// Close закрывает соединение с базой данных
func (p *PostgresDB) Close() {
	if p.Pool != nil {
		p.Pool.Close()
		p.Logger.Info("Соединение с PostgreSQL закрыто")
	}
}

// Ping проверяет соединение с базой данных
func (p *PostgresDB) Ping(ctx context.Context) error {
	if err := p.Pool.Ping(ctx); err != nil {
		return errors.NewDatabaseError(err, "ошибка при проверке соединения с PostgreSQL")
	}
	return nil
}

// Transaction выполняет функцию в транзакции
// func (p *PostgresDB) Transaction(ctx context.Context, fn func(ctx context.Context, tx pgxpool.Tx) error) error {
// 	tx, err := p.Pool.Begin(ctx)
// 	if err != nil {
// 		return errors.NewDatabaseError(err, "ошибка при начале транзакции")
// 	}

// 	defer func() {
// 		if r := recover(); r != nil {
// 			if rbErr := tx.Rollback(ctx); rbErr != nil {
// 				p.Logger.Error("Ошибка при откате транзакции после паники",
// 					zap.Any("panic", r),
// 					zap.Error(rbErr))
// 			}
// 			panic(r) // Re-throw panic after rollback
// 		}
// 	}()

// 	if err := fn(ctx, tx); err != nil {
// 		if rbErr := tx.Rollback(ctx); rbErr != nil {
// 			p.Logger.Error("Ошибка при откате транзакции",
// 				zap.Error(err),
// 				zap.Error(rbErr))
// 			return fmt.Errorf("ошибка при выполнении и откате транзакции: %v, %v", err, rbErr)
// 		}
// 		return err
// 	}

// 	if err := tx.Commit(ctx); err != nil {
// 		return errors.NewDatabaseError(err, "ошибка при фиксации транзакции")
// 	}

// return nil
func (p *PostgresDB) Transaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	// Создание транзакции через пул pgxpool
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return errors.NewDatabaseError(err, "ошибка при начале транзакции")
	}

	defer func() {
		if r := recover(); r != nil {
			// При панике, пытаемся откатить транзакцию
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				p.Logger.Error("Ошибка при откате транзакции после паники",
					zap.Any("panic", r),
					zap.Error(rbErr))
			}
			panic(r) // Re-throw panic after rollback
		}
	}()

	// Выполнение функции в транзакции
	if err := fn(ctx, tx); err != nil {
		// Если ошибка, откатываем транзакцию
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			p.Logger.Error("Ошибка при откате транзакции",
				zap.Error(err),
				zap.Error(rbErr))
			return fmt.Errorf("ошибка при выполнении и откате транзакции: %v, %v", err, rbErr)
		}
		return err
	}

	// Коммит транзакции
	if err := tx.Commit(ctx); err != nil {
		return errors.NewDatabaseError(err, "ошибка при фиксации транзакции")
	}

	return nil
}
