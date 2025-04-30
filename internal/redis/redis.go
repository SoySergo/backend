package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/SoySergo/backend/config"
	"github.com/redis/go-redis/v9"
)

func InitRedis(ctx context.Context, cfg *config.RedisConfig) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	// Проверка соединения
	if err := rdb.Ping(ctx).Err(); err != nil {
		panic(fmt.Errorf("не удалось подключиться к Redis: %w", err))
	}

	testMessage(ctx, rdb)

	return rdb
}

func testMessage(ctx context.Context, rdb *redis.Client) {
	// Пример: запись и чтение
	err := rdb.Set(ctx, "mykey", "Hello from config!", time.Minute).Err()
	if err != nil {
		log.Fatalf("Ошибка записи в Redis: %v", err)
	}

	val, err := rdb.Get(ctx, "mykey").Result()
	if err != nil {
		log.Fatalf("Ошибка чтения из Redis: %v", err)
	}

	fmt.Println("Redis ответ:", val)
}
