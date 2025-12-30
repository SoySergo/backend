package attributes

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	attributesModels "github.com/SoySergo/backend/internal/modules/attributes/domain/models"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

func (r *pgRepo) InsertAttribute(ctx context.Context, name string) (*attributesModels.Attribute, error) {
	const operation = "attributes.CreateAttribute"
	start := time.Now()

	query := `INSERT INTO attributes (name) VALUES ($1) RETURNING id, name`

	attr := &attributesModels.Attribute{}

	err := r.db.Pool.QueryRow(ctx, query, name).Scan(&attr.ID, &attr.Name)
	if err != nil {
		r.logger.Error("failed to insert attribute", zap.Error(err))
		metrics.ObserveError("DATABASE", "pgRepo.Create")
		return nil, errors.NewDatabaseError(err, "failed to insert attribute into database")
	}
	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	return attr, nil
}

func (r *pgRepo) InsertAttributes(ctx context.Context, items []attributesModels.AttributeTypeName) ([]attributesModels.Attribute, error) {
	const operation = "attributes.InsertAttributes"
	start := time.Now()

	// Если входной список пустой — ничего не делаем
	if len(items) == 0 {
		return nil, nil
	}

	r.logger.Debug("InsertAttributes", zap.Int("Start save length attributes: ", len(items)))

	// Начинаем транзакцию
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		r.logger.Error("не удалось начать транзакцию",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "ошибка начала транзакции")
	}
	// Откат на случай ошибки или паники
	defer tx.Rollback(ctx)

	// Подготавливаем SQL-запрос на вставку
	stmtName := "insert_attribute_stmt"
	query := `INSERT INTO attributes (type, name) VALUES ($1, $2) RETURNING id, type, name`

	_, err = tx.Prepare(ctx, stmtName, query)
	if err != nil {
		r.logger.Error("не удалось подготовить SQL-запрос",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "ошибка подготовки запроса")
	}

	var attributes []attributesModels.Attribute

	// Вставляем каждый атрибут по отдельности
	for _, item := range items {
		var attr attributesModels.Attribute
		err = tx.QueryRow(ctx, stmtName, item.Type, item.Name).Scan(&attr.ID, &attr.Type, &attr.Name)
		if err != nil {
			r.logger.Error("не удалось вставить атрибут",
				zap.String("type", item.Type),
				zap.String("name", item.Name),
				zap.Error(err),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "ошибка вставки атрибута")
		}
		r.logger.Debug("InsertAttributes", zap.Any("Saved to DB: ", attr))
		attributes = append(attributes, attr)
	}

	// Коммитим транзакцию
	if err = tx.Commit(ctx); err != nil {
		r.logger.Error("не удалось зафиксировать транзакцию", zap.Error(err))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "ошибка коммита транзакции")
	}

	// Фиксируем метрику успешного выполнения
	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	// Кэшируем вставленные атрибуты в Redis
	for _, attr := range attributes {
		cacheKey := fmt.Sprintf("attribute:type:%s:name:%s", attr.Type, attr.Name)

		err = r.redis.Set(ctx, cacheKey, strconv.Itoa(attr.ID), 24*time.Hour*30).Err()
		if err != nil {
			r.logger.Warn("не удалось закэшировать атрибут в Redis",
				zap.String("operation", operation),
				zap.String("type", attr.Type),
				zap.String("name", attr.Name),
				zap.Error(err),
			)
		}
		r.logger.Debug("InsertAttributes", zap.String("Saved to cache with key: ", cacheKey))
	}

	return attributes, nil
}

func (r *pgRepo) InsertConnectionWithEstate(ctx context.Context,
	attributes []attributesModels.AttributesConnectionWithEstate) error {
	const operation = "attributes.InsertConnectionWithEstate"
	start := time.Now()

	batch := &pgx.Batch{}

	query := `INSERT INTO attributes_resident_estate (attributes_id, resident_estate_id) VALUES ($1, $2)`

	for _, v := range attributes {
		batch.Queue(query, v.AttributeID, v.EstateID)
	}

	br := r.db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	for range batch.Len() {
		if _, err := br.Exec(); err != nil {
			r.logger.Error("failed to insert translation in batch", zap.Error(err))
			metrics.ObserveError("DATABASE", "InsertTranslationsBatch")
			return errors.NewDatabaseError(err, "failed to insert translation")
		}
	}
	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	return nil
}
