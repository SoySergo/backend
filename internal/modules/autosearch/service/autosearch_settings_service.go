package autoSearchService

import (
	"context"

	autoSearchDomain "github.com/SoySergo/backend/internal/modules/autosearch/domain"
	autoSearchDomainRepository "github.com/SoySergo/backend/internal/modules/autosearch/domain/repository"
	autoSearchDomainService "github.com/SoySergo/backend/internal/modules/autosearch/domain/service"
	"go.uber.org/zap"
)

type AutoSearchSettings struct {
	logger     *zap.Logger
	repository autoSearchDomainRepository.SettingsRepository
}

func NewAutoSearchSettingsService(
	logger *zap.Logger,
	repository autoSearchDomainRepository.SettingsRepository,
) autoSearchDomainService.SettingsService {
	return &AutoSearchSettings{
		logger:     logger,
		repository: repository,
	}
}

func (s *AutoSearchSettings) GetUserSettings(ctx context.Context, settingsID, userID int) (autoSearchDomain.UserSettings, error) {
	return s.repository.GetUserSettings(ctx, settingsID, userID)
}
func (s *AutoSearchSettings) GetUserSettingsList(ctx context.Context, userID int, isActive *bool) ([]autoSearchDomain.UserSettings, error) {
	return s.repository.GetUserSettingsList(ctx, userID, isActive)
}
func (s *AutoSearchSettings) CreateSettings(ctx context.Context, settings autoSearchDomain.UserSettings) (autoSearchDomain.UserSettings, error) {
	return s.repository.CreateSettings(ctx, settings)
}
func (s *AutoSearchSettings) UpdateSettings(ctx context.Context, id, userID int, settings autoSearchDomain.UserSettingsUpdate) (autoSearchDomain.UserSettings, error) {
	return s.repository.PatchSettings(ctx, id, userID, settings)
}
func (s *AutoSearchSettings) DeleteSettings(ctx context.Context, id, userID int) error {
	return s.repository.DeleteSettings(ctx, id, userID)
}
