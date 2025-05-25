package userRepository

import (
	"context"
	"fmt"
	"strings"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	userDto "github.com/SoySergo/backend/internal/modules/user/api/dto"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type OwnerRepo struct {
	db     *database.PostgresDB
	logger *zap.Logger
}
type OwnerRepository interface {
	FindByNameAndPhone(ctx context.Context, owners []userDto.Owner) (map[string]uint64, error)
	CreateOwners(ctx context.Context, owners []userDto.Owner) (map[string]uint64, error)
}

func NewOwnerRepository(db *database.PostgresDB, logger *zap.Logger) OwnerRepository {
	return &OwnerRepo{db: db, logger: logger}
}

// FindByNameAndPhone ищет владельцев по имени и телефону
func (r *OwnerRepo) FindByNameAndPhone(ctx context.Context, owners []userDto.Owner) (map[string]uint64, error) {
	r.logger.Debug("check owner FindByNameAndPhone", zap.Int("ownersCount", len(owners)))
	// Создаем карту для хранения результатов
	result := make(map[string]uint64)

	// Отбираем только владельцев с телефонами
	ownersWithPhone := make([]userDto.Owner, 0)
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
		var id uint64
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
func (r *OwnerRepo) CreateOwners(ctx context.Context, owners []userDto.Owner) (map[string]uint64, error) {
	result := make(map[string]uint64)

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
		var id uint64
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
