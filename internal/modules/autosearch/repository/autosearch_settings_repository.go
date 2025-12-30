package autoSearchRepository

import (
	"context"
	"fmt"
	"strings"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type AutoSearchSettingsRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewAutoSearchSettingsRepository(db *database.PostgresDB, logger *zap.Logger) autoSearchDomainRepository.SettingsRepository {
	return &AutoSearchSettingsRepository{
		db:     db,
		logger: logger,
	}
}

func (r *AutoSearchSettingsRepository) GetUserSettings(ctx context.Context, settingsID, userID int) (autoSearchDomain.UserSettings, error) {
	// operation := "AutoSearch.Repository.GetUserSettings"

	var result autoSearchDomain.UserSettings

	query := `
		SELECT id, channel_type, send_type, interval, regularly, is_active, filter_id, date_create, date_update, lang
		FROM auto_search_estate_settings 
		WHERE user_id = $1 AND id = $2
	`

	err := r.db.Pool.QueryRow(ctx, query, userID, settingsID).Scan(
		&result.ID,
		&result.ChannelType,
		&result.SendType,
		&result.Interval,
		&result.Regularly,
		&result.IsActive,
		&result.FilterID,
		&result.Lang,
		&result.DateCreate,
		&result.DateUpdate,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return autoSearchDomain.UserSettings{}, errors.NewEmptyResultError("Settings not found")
		}
		return autoSearchDomain.UserSettings{}, errors.NewDatabaseError(
			err,
			fmt.Sprintf("failed to get user settings. UserID: %v, SettingsID: %v", userID, settingsID))
	}

	return result, nil

}

func (r *AutoSearchSettingsRepository) GetUserSettingsList(ctx context.Context, userID int, isActive *bool) ([]autoSearchDomain.UserSettings, error) {
	var result []autoSearchDomain.UserSettings

	var condition string

	if isActive == nil {
		condition = ""
	} else if *isActive {
		condition = "AND is_active = true"
	} else {
		condition = "AND is_active = false"
	}

	query := fmt.Sprintf(`
		SELECT id, channel_type, send_type, interval, regularly, is_active, filter_id, date_create, date_update
		FROM auto_search_estate_settings 
		WHERE user_id = $1 %s
		ORDER BY date_update DESC
	`, condition)

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "Error getting list settings by userID")
	}

	for rows.Next() {

		var userSettings autoSearchDomain.UserSettings

		if err := rows.Scan(
			&userSettings.ID,
			&userSettings.ChannelType,
			&userSettings.SendType,
			&userSettings.Interval,
			&userSettings.Regularly,
			&userSettings.IsActive,
			&userSettings.FilterID,
			&userSettings.DateCreate,
			&userSettings.DateUpdate,
		); err != nil {
			r.logger.Warn("row scan failed", zap.Error(err))
			continue
		}

		result = append(result, userSettings)
	}

	if result == nil {
		return nil, errors.NewEmptyResultError("Settings not found")
	}

	return result, nil
}

func (r *AutoSearchSettingsRepository) CreateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error) {
	query := `
		INSERT INTO auto_search_estate_settings 
		(channel_type, send_type, interval, regularly, user_id, filter_id, lang) 
		VALUES ($1, $2, $3, $4, $5, $6, $7) 
		RETURNING id, is_active, date_create, date_update;
	`

	row := r.db.Pool.QueryRow(
		ctx,
		query,
		settings.ChannelType,
		settings.SendType,
		settings.Interval,
		settings.Regularly,
		settings.UserID,
		settings.FilterID,
		settings.Lang,
	)

	err := row.Scan(
		&settings.ID,
		&settings.IsActive,
		&settings.DateCreate,
		&settings.DateUpdate,
	)

	if err != nil {
		r.logger.Error("AutoSearchSettings.CreateSettings", zap.Error(err), zap.Any("Settings", settings))
		return settings, errors.NewDatabaseError(err, "Error creating settings")
	}

	return settings, nil

}

func (r *AutoSearchSettingsRepository) PatchSettings(ctx context.Context, id, userID int, update autoSearchDomain.UserSettingsUpdate) (autoSearchDomain.UserSettings, error) {
	var setClauses []string
	var args []interface{}
	argPos := 1

	if update.ChannelType != nil {
		setClauses = append(setClauses, fmt.Sprintf("channel_type = $%d", argPos))
		args = append(args, *update.ChannelType)
		argPos++
	}
	if update.SendType != nil {
		setClauses = append(setClauses, fmt.Sprintf("send_type = $%d", argPos))
		args = append(args, *update.SendType)
		argPos++
	}
	if update.Interval != nil {
		setClauses = append(setClauses, fmt.Sprintf("interval = $%d", argPos))
		args = append(args, *update.Interval)
		argPos++
	}
	if update.Regularly != nil {
		setClauses = append(setClauses, fmt.Sprintf("regularly = $%d", argPos))
		args = append(args, *update.Regularly)
		argPos++
	}
	if update.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argPos))
		args = append(args, *update.IsActive)
		argPos++
	}

	if update.FilterID != nil {
		setClauses = append(setClauses, fmt.Sprintf("filter_id = $%d", argPos))
		args = append(args, *update.IsActive)
		argPos++
	}

	// Всегда обновляем дату изменения
	setClauses = append(setClauses, "date_update = NOW()")

	// Формируем полный запрос
	query := fmt.Sprintf(`
        UPDATE auto_search_estate_settings
        SET %s
        WHERE id = $%d AND user_id = $%d
        RETURNING id, channel_type, send_type, interval, regularly, is_active, filter_id, date_create, date_update;
    `, strings.Join(setClauses, ", "), argPos, argPos+1)

	args = append(args, id, userID)

	row := r.db.Pool.QueryRow(ctx, query, args...)

	var updatedSettings autoSearchDomain.UserSettings
	err := row.Scan(
		&updatedSettings.ID,
		&updatedSettings.ChannelType,
		&updatedSettings.SendType,
		&updatedSettings.Interval,
		&updatedSettings.Regularly,
		&updatedSettings.IsActive,
		&updatedSettings.FilterID,
		&updatedSettings.DateCreate,
		&updatedSettings.DateUpdate,
	)
	if err != nil {
		r.logger.Error("AutoSearchSettings.PatchSettings", zap.Error(err))
		return updatedSettings, errors.NewDatabaseError(err, "Error patch updating settings")
	}

	return updatedSettings, nil
}

func (r *AutoSearchSettingsRepository) DeleteSettings(ctx context.Context, id, userID int) error {
	query := `
		DELETE FROM auto_search_estate_settings
		WHERE id = $1 AND user_id = $2;
	`

	cmdTag, err := r.db.Pool.Exec(ctx, query, id, userID)
	if err != nil {
		r.logger.Error("AutoSearchSettings.DeleteSettings", zap.Error(err), zap.Int("id", id), zap.Int("userID", userID))
		return errors.NewDatabaseError(err, "Error deleting settings")
	}

	if cmdTag.RowsAffected() == 0 {
		return errors.NewEmptyResultError("Settings not found")
	}

	return nil

}
