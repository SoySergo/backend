package autoSearchRepository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/database"
	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainDTO "github.com/SoySergo/backend/internal/modules/autosearch/domain/dto"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	"github.com/jackc/pgx/v5"

	"go.uber.org/zap"
)

type AutoSearchRepo struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewAutoSearchRepository(db *database.PostgresDB, logger *zap.Logger) autoSearchDomainRepository.AutoSearchRepository {
	return &AutoSearchRepo{
		db:     db,
		logger: logger,
	}
}

func (r *AutoSearchRepo) GetPropertyIDs(
	ctx context.Context,
	params autoSearchDomainDTO.AutoSearchQueryParams,
	userID int,
) ([]uint64, error) {

	var (
		queryBuilder strings.Builder
		args         []interface{}
		conditions   []string
		argIdx       = 1
	)

	// Базовый SELECT
	queryBuilder.WriteString(`
		SELECT estate_id
		FROM auto_search_resident_estate_list
		WHERE user_id = $1
	`)
	args = append(args, userID)
	argIdx++

	// Условие по filter_id
	if params.FilterID != nil {
		conditions = append(conditions, fmt.Sprintf("filter_id = $%d", argIdx))
		args = append(args, *params.FilterID)
		argIdx++
	}

	// Условие по date_start
	if params.DateStart != nil {
		conditions = append(conditions, fmt.Sprintf("date_create >= $%d", argIdx))
		args = append(args, *params.DateStart)
		argIdx++
	}

	// Условие по date_end
	if params.DateEnd != nil {
		conditions = append(conditions, fmt.Sprintf("date_create <= $%d", argIdx))
		args = append(args, *params.DateEnd)
		argIdx++
	}

	// Применение условий
	if len(conditions) > 0 {
		queryBuilder.WriteString(" AND ")
		queryBuilder.WriteString(strings.Join(conditions, " AND "))
	}

	// Сортировка
	sortField := "date_create"
	if params.Sort != "" {
		switch params.Sort {
		case "date", "date_create":
			sortField = "date_create"
		case "id":
			sortField = "estate_id"
		default:
			// можно вернуть ошибку или проигнорировать
		}
	}

	sortOrder := "DESC"
	if strings.ToLower(params.Order) == "asc" {
		sortOrder = "ASC"
	}

	queryBuilder.WriteString(fmt.Sprintf(" ORDER BY %s %s", sortField, sortOrder))

	r.logger.Debug("final query", zap.String("Query", queryBuilder.String()))
	// Выполнение запроса
	rows, err := r.db.Pool.Query(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uint64
	for rows.Next() {
		var id uint64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

// ActiveUsersFromPropertiesMatchCriterias находит активных пользователей, чьи фильтры совпадают с переданными критериями
func (r *AutoSearchRepo) ActiveUsersFromPropertiesMatchCriterias(
	ctx context.Context,
	criterias []autoSearchDomain.PropertyMatchCriteria,
) (map[uint64][]autoSearchDomain.UserSettings, error) {

	r.logger.Info("Starting search for active users", zap.Int("criterias_count", len(criterias)))

	if len(criterias) == 0 {
		r.logger.Warn("No criterias provided")
		return make(map[uint64][]autoSearchDomain.UserSettings), nil
	}

	// Строим SQL запрос с динамическими условиями
	query, args := r.buildMatchingUsersQuery(criterias)

	r.logger.Debug("Executing query",
		zap.String("query", query),
		zap.Int("args_count", len(args)),
	)

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		r.logger.Error("Failed to execute query", zap.Error(err))
		return nil, fmt.Errorf("failed to query matching users: %w", err)
	}
	defer rows.Close()

	result := make(map[uint64][]autoSearchDomain.UserSettings)
	var processedCount int

	for rows.Next() {
		var (
			criteriaID  uint64
			settingID   int
			channelType string
			sendType    string
			isActive    bool
			userID      int
			filterID    int
			dateCreate  time.Time
			dateUpdate  *time.Time
			interval    *string
			regularly   *string
			lang        string
		)

		err := rows.Scan(
			&criteriaID,
			&settingID,
			&channelType,
			&sendType,
			&isActive,
			&userID,
			&filterID,
			&dateCreate,
			&dateUpdate,
			&interval,
			&regularly,
			&lang,
		)
		if err != nil {
			r.logger.Error("Failed to scan row", zap.Error(err))
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		userSetting := autoSearchDomain.UserSettings{
			ID:          settingID,
			ChannelType: autoSearchDomain.ChannelType(channelType),
			SendType:    autoSearchDomain.SendType(sendType),
			Interval:    interval,
			Regularly:   regularly,
			IsActive:    isActive,
			UserID:      userID,
			FilterID:    filterID,
			Lang:        lang,
			DateCreate:  dateCreate,
			DateUpdate:  dateUpdate,
		}

		r.logger.Debug("Found matching user setting",
			zap.Uint64("criteria_id", criteriaID),
			zap.Int("setting_id", settingID),
			zap.Int("user_id", userID),
			zap.String("channel_type", channelType),
		)

		result[criteriaID] = append(result[criteriaID], userSetting)
		processedCount++
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("Error iterating rows", zap.Error(err))
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	r.logger.Info("Successfully found matching users",
		zap.Int("total_settings", processedCount),
		zap.Int("unique_criterias_matched", len(result)),
	)

	return result, nil
}

// buildMatchingUsersQuery строит динамический SQL запрос для поиска совпадающих пользователей
func (r *AutoSearchRepo) buildMatchingUsersQuery(criterias []autoSearchDomain.PropertyMatchCriteria) (string, []interface{}) {
	var args []interface{}
	argIndex := 1

	baseQuery := `
		SELECT 
			c.criteria_id::bigint,
			s.id,
			s.channel_type,
			s.send_type,
			s.is_active,
			s.user_id,
			s.filter_id,
			s.date_create,
			s.date_update,
			s.interval,
			s.regularly,
			s.lang
		FROM auto_search_estate_settings s
		JOIN resident_estate_filters f ON s.filter_id = f.id
		LEFT JOIN filter_geometry_resident_estate g ON g.filter_id = f.id
		CROSS JOIN (VALUES `

	// Добавляем все критерии как VALUES
	var valuesParts []string
	for _, criteria := range criterias {
		valuesParts = append(valuesParts, fmt.Sprintf("(%d)", criteria.ID))
	}

	baseQuery += strings.Join(valuesParts, ", ") + ") AS c(criteria_id) WHERE s.is_active = true"

	// Для каждого критерия создаем условие
	var criteriaConditions []string
	for _, criteria := range criterias {
		var subConditions []string

		// Добавляем условие для ID критерия
		subConditions = append(subConditions, fmt.Sprintf("c.criteria_id = %d", criteria.ID))

		// Проверяем каждое поле фильтра
		if criteria.CountryID != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.country_ids IS NULL OR $%d = ANY(f.country_ids))", argIndex))
			args = append(args, criteria.CountryID)
			argIndex++
		}

		if criteria.RegionID != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.region_ids IS NULL OR $%d = ANY(f.region_ids))", argIndex))
			args = append(args, criteria.RegionID)
			argIndex++
		}

		if criteria.ProvinceID != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.province_ids IS NULL OR $%d = ANY(f.province_ids))", argIndex))
			args = append(args, criteria.ProvinceID)
			argIndex++
		}

		if criteria.CityID != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.city_ids IS NULL OR $%d = ANY(f.city_ids))", argIndex))
			args = append(args, criteria.CityID)
			argIndex++
		}

		if criteria.DistrictID != nil {
			subConditions = append(subConditions, fmt.Sprintf("(f.district_ids IS NULL OR $%d = ANY(f.district_ids))", argIndex))
			args = append(args, *criteria.DistrictID)
			argIndex++
		}

		if criteria.NeighborhoodID != nil {
			subConditions = append(subConditions, fmt.Sprintf("(f.neighborhood_ids IS NULL OR $%d = ANY(f.neighborhood_ids))", argIndex))
			args = append(args, *criteria.NeighborhoodID)
			argIndex++
		}

		if criteria.CategoryID != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.category_ids IS NULL OR $%d = ANY(f.category_ids))", argIndex))
			args = append(args, criteria.CategoryID)
			argIndex++
		}

		// Проверка цены (между min_price и max_price)
		if criteria.Price != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.min_price IS NULL OR f.min_price <= $%d)", argIndex))
			subConditions = append(subConditions, fmt.Sprintf("(f.max_price IS NULL OR f.max_price >= $%d)", argIndex))
			args = append(args, criteria.Price)
			argIndex++
		}

		// Проверка площади (между min_area и max_area)
		if criteria.Area != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.min_area IS NULL OR f.min_area <= $%d)", argIndex))
			subConditions = append(subConditions, fmt.Sprintf("(f.max_area IS NULL OR f.max_area >= $%d)", argIndex))
			args = append(args, criteria.Area)
			argIndex++
		}

		if criteria.Rooms != 0 {
			subConditions = append(subConditions, fmt.Sprintf("(f.rooms IS NULL OR $%d = ANY(f.rooms))", argIndex))
			args = append(args, criteria.Rooms)
			argIndex++
		}

		subConditions = append(subConditions,
			fmt.Sprintf(`(g.geometry IS NULL OR ST_Intersects(
			g.geometry, ST_SetSRID(ST_MakePoint($%d, $%d), 4326)))`, argIndex, argIndex+1))
		args = append(args, criteria.Coordinates[0], criteria.Coordinates[1])
		argIndex += 2

		if len(subConditions) > 1 {
			criteriaConditions = append(criteriaConditions, "("+strings.Join(subConditions, " AND ")+")")
		}
	}

	if len(criteriaConditions) > 0 {
		baseQuery += " AND (" + strings.Join(criteriaConditions, " OR ") + ")"
	}

	baseQuery += " ORDER BY s.user_id, s.id"

	r.logger.Debug("Query", zap.String("Query", baseQuery))

	return baseQuery, args
}

// Сохраняю подходящие в лист
func (r *AutoSearchRepo) SaveCollection(
	ctx context.Context,
	collection []autoSearchDomain.SaveToList,
) error {
	if len(collection) == 0 {
		return nil
	}

	const batchSize = 100

	if len(collection) <= batchSize {
		return r.insertBatch(ctx, collection)
	}

	// Для > 100 — используем pgx.Batch
	batch := &pgx.Batch{}

	for _, s := range collection {
		batch.Queue(
			`INSERT INTO auto_search_resident_estate_list (settings_id, filter_id, estate_id, user_id)
			 VALUES ($1, $2, $3, $4)`,
			s.SettingsID,
			s.FilterID,
			s.EstateID,
			s.UserID,
		)
	}

	br := r.db.Pool.SendBatch(ctx, batch)
	defer br.Close()

	// Обходим все результаты и проверяем на ошибки
	for i := 0; i < len(collection); i++ {
		if _, err := br.Exec(); err != nil {
			r.logger.Error("pgx.Batch insert failed",
				zap.Error(err),
				zap.Int("item_index", i),
			)
			return fmt.Errorf("pgx.Batch insert failed at index %d: %w", i, err)
		}
	}

	return nil
}

func (r *AutoSearchRepo) insertBatch(
	ctx context.Context,
	batch []autoSearchDomain.SaveToList,
) error {
	if len(batch) == 0 {
		return nil
	}

	const insertQuery = `
		INSERT INTO auto_search_resident_estate_list (settings_id, filter_id, estate_id, user_id)
		VALUES %s
	`

	var (
		valueStrings []string
		valueArgs    []interface{}
		argIndex     = 1
	)

	for _, s := range batch {
		valueStrings = append(valueStrings, fmt.Sprintf("($%d,$%d,$%d,$%d)",
			argIndex, argIndex+1, argIndex+2, argIndex+3))
		valueArgs = append(valueArgs, s.SettingsID, s.FilterID, s.EstateID, s.UserID)
		argIndex += 4
	}

	query := fmt.Sprintf(insertQuery, strings.Join(valueStrings, ","))
	_, err := r.db.Pool.Exec(ctx, query, valueArgs...)
	if err != nil {
		r.logger.Error("insert batch error",
			zap.Error(err),
			zap.Int("batch_size", len(batch)))
		return fmt.Errorf("insert batch error: %w", err)
	}

	return nil
}
