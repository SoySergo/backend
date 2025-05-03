package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	"github.com/SoySergo/backend/internal/modules/attributes/domain"
	"go.uber.org/zap"
)

func (r *pgRepo) InsertAttribute(ctx context.Context, name string) (*domain.Attribute, error) {
	const operation = "attributes.CreateAttribute"
	start := time.Now()

	query := `INSERT INTO attributes (name) VALUES ($1) RETURNING id, name`

	attr := &domain.Attribute{}

	err := r.db.Pool.QueryRow(ctx, query, name).Scan(&attr.ID, &attr.Name)
	if err != nil {
		r.logger.Error("failed to insert attribute", zap.Error(err))
		metrics.ObserveError("DATABASE", "pgRepo.Create")
		return nil, errors.NewDatabaseError(err, "failed to insert attribute into database")
	}
	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	return attr, nil
}

func (r *pgRepo) InsertAttributes(ctx context.Context, names []string) ([]domain.Attribute, error) {
	const operation = "attributes.InsertAttributes"

	start := time.Now()

	if len(names) == 0 {
		return nil, nil
	}

	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		r.logger.Error("failed to begin transaction",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "failed to begin transaction")
	}
	defer tx.Rollback(ctx) // ensures rollback on panic or early return

	stmtName := "insert_attribute_stmt"
	query := `INSERT INTO attributes (name) VALUES ($1) RETURNING id, name`

	_, err = tx.Prepare(ctx, stmtName, query)
	if err != nil {
		r.logger.Error("failed to prepare statement",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "failed to prepare insert statement")
	}

	var attributes []domain.Attribute
	for _, name := range names {
		var attribute domain.Attribute
		err = tx.QueryRow(ctx, stmtName, name).Scan(&attribute.ID, &attribute.Name)
		if err != nil {
			r.logger.Error("failed to insert attribute", zap.Error(err),
				zap.String("name", attribute.Name),
				zap.String("operation", operation))
			metrics.ObserveError("DATABASE", operation)
			return nil, errors.NewDatabaseError(err, "failed to insert attribute")
		}
		attributes = append(attributes, attribute)
	}

	if err = tx.Commit(ctx); err != nil {
		r.logger.Error("failed to commit transaction", zap.Error(err))
		metrics.ObserveError("DATABASE", operation)
		return nil, errors.NewDatabaseError(err, "failed to commit transaction")
	}

	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	// Кладем в Redis
	for _, v := range attributes {
		cacheKey := fmt.Sprintf("attribute:name:%s", v.Name)

		err = r.redis.Set(ctx, cacheKey, strconv.Itoa(v.ID), 24*time.Hour*30).Err()

		if err != nil {
			r.logger.Warn("failed to cache attribute Name",
				zap.String("operation", operation),
				zap.String("name", v.Name),
				zap.Error(err),
			)
		}
	}

	return attributes, nil
}
