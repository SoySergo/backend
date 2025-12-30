package autoSearchDomainService

import (
	"context"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainDTO "github.com/SoySergo/backend/internal/modules/autosearch/domain/dto"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
)

type SettingsService interface {
	GetUserSettings(ctx context.Context, settingsID, userID int) (autoSearchDomain.UserSettings, error)
	GetUserSettingsList(ctx context.Context, userID int, isActive *bool) ([]autoSearchDomain.UserSettings, error)
	CreateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error)
	UpdateSettings(ctx context.Context, id, userID int, update autoSearchDomain.UserSettingsUpdate) (autoSearchDomain.UserSettings, error)
	DeleteSettings(ctx context.Context, id, userID int) error
}

type AutoSearchService interface {
	AutoSearchListing(
		ctx context.Context,
		query autoSearchDomainDTO.AutoSearchQueryParams,
		userID int,
	) (residentEstateModels.ListingResponse, error)
	// ActiveUsersPropertyMatchCriteria(ctx context.Context, params autoSearchDomain.PropertyMatchCriteria) ([]autoSearchDomain.UserSettings, error)
	// AddPropertyToList(ctx context.Context, userID int, estateID uint64) error
	// UserPropertyIDsFromList(ctx context.Context, query autoSearchDomainDTO.AutoSearchQueryParams, userID int) ([]uint64, error)
	// DeletePropertFromList(ctx context.Context, userID int, estateID uint64) error
}
