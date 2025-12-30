package residentEstateRepoDB

import (
	"context"
	"fmt"

	filterDomain "github.com/SoySergo/backend/internal/modules/filter/domain"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	"go.uber.org/zap"
)

func (r *ResidentEstateRepo) ListingCount(
	ctx context.Context,
	filters filterDomain.ResidentEstateFiltersFool,
	page int,
	markers []*markerDomain.Marker,
) (residentEstateModels.ListingDetails, error) {
	r.logger.Debug("start listing count")

	// Устанавливаем язык по умолчанию
	lang := filters.Lang
	if lang == "" {
		lang = "es"
	}

	// Строим query builder
	qb := buildFilters(r.logger, filters, markers)
	whereClause := qb.GetWhereClause()
	args := qb.GetArgs()

	// Собираем запрос
	query := fmt.Sprintf("SELECT COUNT(*) FROM resident_estate re %s", whereClause)
	r.logger.Debug("final count query", zap.String("query", query))

	var count int
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		r.logger.Error("failed to count listings", zap.Error(err))
		return residentEstateModels.ListingDetails{}, fmt.Errorf("failed to count listings: %w", err)
	}

	// Пагинация
	const pageSize = 30
	totalPages := (count + pageSize - 1) / pageSize

	if page <= 0 {
		page = 1
	}

	return residentEstateModels.ListingDetails{
		Count:      count,
		Page:       page,
		TotalPages: totalPages,
	}, nil
}

func (r *ResidentEstateRepo) Count(
	ctx context.Context,
	filters filterDomain.ResidentEstateFiltersFool,
	markers []*markerDomain.Marker,
) (int64, error) {
	r.logger.Debug("start count")

	// Строим query builder
	qb := buildFilters(r.logger, filters, markers)
	whereClause := qb.GetWhereClause()
	args := qb.GetArgs()

	// Собираем запрос
	query := fmt.Sprintf("SELECT COUNT(*) FROM resident_estate re %s", whereClause)
	r.logger.Debug("final count query", zap.String("query", query))

	var count int64
	err := r.db.Pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		r.logger.Error("failed to count listings", zap.Error(err))
		return 0, fmt.Errorf("failed to count listings: %w", err)
	}

	return count, nil
}

func (r *ResidentEstateRepo) GetCountByIds(ctx context.Context, ids []uint64) (int64, error) {
	query := "SELECT COUNT(*) FROM resident_estate re WHERE re.id = ANY($1)"

	var count int64
	err := r.db.Pool.QueryRow(ctx, query, ids).Scan(&count)
	if err != nil {
		r.logger.Error("failed to count listings", zap.Error(err))
		return 0, fmt.Errorf("failed to count listings: %w", err)
	}

	return count, nil
}

func (r *ResidentEstateRepo) GetCountDetailsByIds(ctx context.Context, page int, ids []uint64) (residentEstateModels.ListingDetails, error) {
	query := "SELECT COUNT(*) FROM resident_estate re WHERE re.id = ANY($1)"

	var count int
	err := r.db.Pool.QueryRow(ctx, query, ids).Scan(&count)
	if err != nil {
		r.logger.Error("failed to count listings", zap.Error(err))
		return residentEstateModels.ListingDetails{}, fmt.Errorf("failed to count listings: %w", err)
	}

	// Пагинация
	const pageSize = 30
	totalPages := (count + pageSize - 1) / pageSize

	if page <= 0 {
		page = 1
	}

	return residentEstateModels.ListingDetails{
		Count:      count,
		Page:       page,
		TotalPages: totalPages,
	}, nil
}
