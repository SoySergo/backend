package repository

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/SoySergo/backend/internal/modules/attributes/domain"
	"github.com/jackc/pgx/v5"

	"go.uber.org/zap"
)

func (r *pgRepo) InsertAttributeTranslationsBatch(
	ctx context.Context,
	items []domain.AttributeCreateTranslations) error {

	const operation = "attributes.InsertTranslations"
	start := time.Now()

	batch := &pgx.Batch{}

	query := `INSERT INTO attribute_translations (attribute_id, language, name) VALUES ($1, $2, $3)`

	for _, item := range items {
		for _, translation := range item.Translations {
			batch.Queue(query, item.ParentID, translation.Language, translation.Name)
		}
	}

	br := r.db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	// Обрабатываем ошибки выполнения каждого запроса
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
