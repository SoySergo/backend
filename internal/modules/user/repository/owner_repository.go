package userRepository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/redis/go-redis/v9"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type OwnerRepo struct {
	db     *database.PostgresDB
	redis  *redis.Client
	logger *zap.Logger
}
type OwnerRepository interface {
	FindByNameAndPhone(ctx context.Context, owners []userDomain.Owner) (map[string]int, error)
	CreateOwners(ctx context.Context, owners []userDomain.Owner) (map[string]int, error)
	GetPhone(ctx context.Context, id int) (string, error)
	GetOwner(ctx context.Context, id int) (*userDomain.OwnerShortInfo, error)
}

func NewOwnerRepository(db *database.PostgresDB, redis *redis.Client, logger *zap.Logger) OwnerRepository {
	return &OwnerRepo{db: db, redis: redis, logger: logger}
}

// FindByNameAndPhone ищет владельцев по имени и телефону
func (r *OwnerRepo) FindByNameAndPhone(ctx context.Context, owners []userDomain.Owner) (map[string]int, error) {
	r.logger.Debug("check owner FindByNameAndPhone", zap.Int("ownersCount", len(owners)))
	// Создаем карту для хранения результатов
	result := make(map[string]int)

	// Отбираем только владельцев с телефонами
	ownersWithPhone := make([]userDomain.Owner, 0)
	for _, owner := range owners {
		if owner.Phone != "" {
			ownersWithPhone = append(ownersWithPhone, owner)
		}
	}
	r.logger.Debug("filtered owners with phone", zap.Int("ownersWithPhoneCount", len(ownersWithPhone)))

	// Если нет владельцев с телефонами, возвращаем пустую карту
	if len(ownersWithPhone) == 0 {
		r.logger.Info("no owners with phone found")
		return result, nil
	}

	// Создаем параметры для запроса
	params := make([]interface{}, 0, len(ownersWithPhone)*2)
	searchConditions := make([]string, 0, len(ownersWithPhone))

	for i, owner := range ownersWithPhone {
		paramIndex := i*2 + 1
		searchConditions = append(searchConditions, fmt.Sprintf("(name = $%d AND phone = $%d)", paramIndex, paramIndex+1))
		params = append(params, owner.Name, owner.Phone)
	}

	// Формируем и выполняем запрос
	query := fmt.Sprintf("SELECT id, name, phone FROM estate_owner WHERE %s",
		strings.Join(searchConditions, " OR "))

	rows, err := r.db.Pool.Query(ctx, query, params...)
	if err != nil {
		return nil, errors.NewEmptyResultError("error finding owners by name and phone")
	}
	defer rows.Close()

	// Обрабатываем результаты
	for rows.Next() {
		var id int
		var name, phone string

		if err := rows.Scan(&id, &name, &phone); err != nil {
			return nil, fmt.Errorf("error scanning owner: %w", err)
		}

		// Создаем ключ для поиска в мапе
		key := fmt.Sprintf("%s:%s", name, phone)
		result[key] = id
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating owners: %w", err)
	}

	r.logger.Debug("found existing owners", zap.Int("foundOwnersCount", len(result)))

	return result, nil
}

// CreateOwners создает новых владельцев и возвращает их ID
func (r *OwnerRepo) CreateOwners(ctx context.Context, owners []userDomain.Owner) (map[string]int, error) {
	result := make(map[string]int)

	if len(owners) == 0 {
		r.logger.Info("no owners to create")
		return result, nil
	}

	// Подготовка массива значений для Batch запроса
	batch := &pgx.Batch{}

	for _, owner := range owners {
		insertQuery := `
			INSERT INTO estate_owner (name, is_owner, company_name, phone, user_id)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, name, phone;
		`
		batch.Queue(insertQuery, owner.Name, owner.IsOwner, owner.CompanyName, owner.Phone, 0)
	}

	// Отправка batch запроса и обработка результатов
	br := r.db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < batch.Len(); i++ {
		var id int
		var name, phone string

		rows, err := br.Query()
		if err != nil {
			return nil, fmt.Errorf("error executing batch query: %w", err)
		}

		if rows.Next() {
			if err := rows.Scan(&id, &name, &phone); err != nil {
				rows.Close()
				return nil, fmt.Errorf("error scanning owner: %w", err)
			}

			// Создаем ключ для поиска в мапе
			key := fmt.Sprintf("%s:%s", name, phone)
			result[key] = id
		}
		rows.Close()
	}

	r.logger.Debug("created new owners", zap.Int("createdOwnersCount", len(result)))

	return result, nil
}

func (r *OwnerRepo) GetPhone(ctx context.Context, id int) (string, error) {
	var phone string
	query := `SELECT phone from estate_owner WHERE id = $1`
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(&phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors.NewEmptyResultError("Owner not found")
		}
		return "", errors.NewDatabaseError(err, fmt.Sprintf("Owner ID %d", id))
	}

	return phone, nil
}

func (r *OwnerRepo) GetOwner(ctx context.Context, id int) (*userDomain.OwnerShortInfo, error) {
	cacheKey := fmt.Sprintf("owner:%d", id)

	r.logger.Debug("GetOwner", zap.String("Check in cache", cacheKey))
	// Попытка достать из кеша
	var owner userDomain.OwnerShortInfo

	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if err := json.Unmarshal([]byte(cachedJSON), &owner); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return &owner, nil
		}
		r.logger.Warn("cache unmarshal failed", zap.Error(err))

	}

	r.logger.Debug("GetOwner", zap.String("Not defined", cacheKey))
	// Если не нашли в кеше — ищем в БД
	query := `SELECT id, name, is_owner, company_name FROM estate_owner WHERE id = $1`
	r.logger.Debug("GetOwner", zap.String("Build query", query))
	err = r.db.Pool.QueryRow(ctx, query, id).Scan(
		&owner.ID,
		&owner.Name,
		&owner.IsOwner,
		&owner.CompanyName,
	)
	if err != nil {
		return nil, errors.NewEmptyResultError("error finding owner by id")
	}

	r.logger.Debug("GetOwner", zap.Any("Detected in db", owner))

	jsonData, err := json.Marshal(owner)
	if err != nil {
		r.logger.Warn("failed to marshal estate", zap.Error(err))
		return &owner, err
	}

	if setErr := r.redis.Set(ctx, cacheKey, jsonData, time.Hour*24*7).Err(); setErr != nil {
		r.logger.Warn("failed to set owner to redis", zap.Error(setErr))
	}

	r.logger.Debug("GetOwner", zap.String("Saved in cache", cacheKey), zap.Any("Owner", owner))

	return &owner, nil
}
