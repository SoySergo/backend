package autoSearchDomainRepository

import (
	"context"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainDTO "github.com/SoySergo/backend/internal/modules/autosearch/domain/dto"
)

type SettingsRepository interface {
	GetUserSettings(ctx context.Context, settingsID, userID int) (autoSearchDomain.UserSettings, error)
	GetUserSettingsList(ctx context.Context, userID int, isActive *bool) ([]autoSearchDomain.UserSettings, error)
	CreateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error)
	PatchSettings(ctx context.Context, id, userID int, update autoSearchDomain.UserSettingsUpdate) (autoSearchDomain.UserSettings, error)
	DeleteSettings(ctx context.Context, id, userID int) error
}

type AutoSearchRepository interface {
	GetPropertyIDs(ctx context.Context, query autoSearchDomainDTO.AutoSearchQueryParams, userID int) ([]uint64, error)
	ActiveUsersFromPropertiesMatchCriterias(
		ctx context.Context,
		criterias []autoSearchDomain.PropertyMatchCriteria,
	) (map[uint64][]autoSearchDomain.UserSettings, error)
	SaveCollection(
		ctx context.Context,
		collection []autoSearchDomain.SaveToList,
	) error
}
