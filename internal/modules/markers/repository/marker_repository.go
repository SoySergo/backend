package markerRepository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	markerDomain "github.com/SoySergo/backend/internal/modules/markers/domain"
	"github.com/jackc/pgx/v5"

	"go.uber.org/zap"
)

type MarkerRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewMarkerRepository(db *database.PostgresDB, logger *zap.Logger) *MarkerRepository {
	return &MarkerRepository{
		db:     db,
		logger: logger,
	}
}

// CreateMarker создает новый маркер
func (r *MarkerRepository) CreateMarker(ctx context.Context, marker *markerDomain.Marker) error {
	query := `
		INSERT INTO markers_resident_estate (type, user_id, resident_estate_id, date_create, date_update)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	err := r.db.Pool.QueryRow(ctx, query,
		marker.Type,
		marker.UserID,
		marker.ResidentEstateID,
		marker.DateCreate,
		marker.DateUpdate,
	).Scan(&marker.ID)

	if err != nil {
		r.logger.Error("failed to create marker", zap.Error(err))
		return errors.NewDatabaseError(err, "failed to create marker")
	}

	return nil
}

// UpsertMarker создает или обновляет маркер
func (r *MarkerRepository) UpsertMarker(ctx context.Context, userID, residentEstateID int, markerType markerDomain.MarkerType) (*markerDomain.Marker, error) {
	query := `
		INSERT INTO markers_resident_estate (type, user_id, resident_estate_id, date_create, date_update)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, resident_estate_id)
		DO UPDATE SET
			type = EXCLUDED.type,
			date_update = EXCLUDED.date_update
		RETURNING id, type, user_id, resident_estate_id, date_create, date_update`

	now := time.Now()
	marker := &markerDomain.Marker{}

	err := r.db.Pool.QueryRow(ctx, query, markerType, userID, residentEstateID, now, now).Scan(
		&marker.ID,
		&marker.Type,
		&marker.UserID,
		&marker.ResidentEstateID,
		&marker.DateCreate,
		&marker.DateUpdate,
	)

	if err != nil {
		r.logger.Error("failed to upsert marker", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to upsert marker")
	}

	return marker, nil
}

// UpdateMarkerType обновляет тип маркера
func (r *MarkerRepository) UpdateMarkerType(ctx context.Context, userID, residentEstateID int, markerType markerDomain.MarkerType) error {
	query := `
		UPDATE markers_resident_estate 
		SET type = $1, date_update = $2
		WHERE user_id = $3 AND resident_estate_id = $4`

	result, err := r.db.Pool.Exec(ctx, query, markerType, time.Now(), userID, residentEstateID)
	if err != nil {
		r.logger.Error("failed to update marker type", zap.Error(err))
		return errors.NewDatabaseError(err, "failed to update marker type")
	}

	if result.RowsAffected() == 0 {
		return errors.NewNotFoundError(nil, "marker not found")
	}

	return nil
}

// GetMarkersByFilter получает маркеры по фильтру
func (r *MarkerRepository) GetMarkersByFilter(ctx context.Context, filter *markerDomain.MarkerFilter) ([]*markerDomain.Marker, error) {
	query := `SELECT id, type, user_id, resident_estate_id, date_create, date_update FROM markers_resident_estate WHERE 1=1`
	args := []interface{}{}
	argIndex := 1

	if filter.UserID != nil {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, *filter.UserID)
		argIndex++
	}

	if len(filter.UserIDs) > 0 {
		placeholders := make([]string, len(filter.UserIDs))
		for i, userID := range filter.UserIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, userID)
			argIndex++
		}
		query += fmt.Sprintf(" AND user_id IN (%s)", strings.Join(placeholders, ","))
	}

	if filter.ResidentEstateID != nil {
		query += fmt.Sprintf(" AND resident_estate_id = $%d", argIndex)
		args = append(args, *filter.ResidentEstateID)
		argIndex++
	}

	if len(filter.ResidentEstateIDs) > 0 {
		placeholders := make([]string, len(filter.ResidentEstateIDs))
		for i, estateID := range filter.ResidentEstateIDs {
			placeholders[i] = fmt.Sprintf("$%d", argIndex)
			args = append(args, estateID)
			argIndex++
		}
		query += fmt.Sprintf(" AND resident_estate_id IN (%s)", strings.Join(placeholders, ","))
	}

	if filter.MarkerType != nil {
		query += fmt.Sprintf(" AND type = $%d", argIndex)
		args = append(args, *filter.MarkerType)
		argIndex++
	}

	query += " ORDER BY date_update DESC"

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		r.logger.Error("failed to get markers by filter", zap.Error(err))
		return nil, errors.NewDatabaseError(err, "failed to get markers by filter")
	}
	defer rows.Close()

	var markers []*markerDomain.Marker
	for rows.Next() {
		marker := &markerDomain.Marker{}
		err := rows.Scan(
			&marker.ID,
			&marker.Type,
			&marker.UserID,
			&marker.ResidentEstateID,
			&marker.DateCreate,
			&marker.DateUpdate,
		)
		if err != nil {
			r.logger.Error("failed to scan marker", zap.Error(err))
			return nil, errors.NewDatabaseError(err, "failed to scan marker")
		}
		markers = append(markers, marker)
	}

	if 0 >= len(markers) {
		details := make(map[string]any)

		if filter.UserID != nil {
			details["userID"] = *filter.UserID
		}
		if len(filter.UserIDs) > 0 {
			details["userIDs"] = filter.UserIDs
		}
		if filter.ResidentEstateID != nil {
			details["residentEstateID"] = *filter.ResidentEstateID
		}
		if len(filter.ResidentEstateIDs) > 0 {
			details["residentEstateIDs"] = filter.ResidentEstateIDs
		}
		if filter.MarkerType != nil {
			details["type"] = *filter.MarkerType
		}

		respErr := errors.NewEmptyResultError("markers not found")
		respErr.Details = details

		return nil, respErr

	}

	return markers, nil
}

// BatchUpsertMarkers выполняет пакетное создание или обновление маркеров
func (r *MarkerRepository) BatchUpsertMarkers(ctx context.Context, operations []*markerDomain.MarkerOperation) error {
	if len(operations) == 0 {
		return nil
	}

	batch := &pgx.Batch{}

	for _, op := range operations {
		switch op.Type {
		case "create", "update":
			query := `
				INSERT INTO markers_resident_estate (type, user_id, resident_estate_id, date_create, date_update)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (user_id, resident_estate_id)
				DO UPDATE SET
					type = EXCLUDED.type,
					date_update = EXCLUDED.date_update`
			batch.Queue(query, op.MarkerType, op.UserID, op.ResidentEstateID, op.Timestamp, op.Timestamp)
		}
	}

	results := r.db.Pool.SendBatch(ctx, batch)
	defer results.Close()

	for i := 0; i < batch.Len(); i++ {
		_, err := results.Exec()
		if err != nil {
			r.logger.Error("failed to execute batch operation", zap.Error(err), zap.Int("operation_index", i))
			return errors.NewDatabaseError(err, "failed to execute batch operation")
		}
	}

	r.logger.Info("batch upsert completed", zap.Int("operations_count", len(operations)))
	return nil
}
