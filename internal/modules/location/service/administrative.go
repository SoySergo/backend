package location

import (
	"context"

	"github.com/SoySergo/backend/internal/translator"
	"github.com/SoySergo/backend/internal/utils"
)

func (s *LocationServ) AdministrativeAllTranslations(ctx context.Context, adminID int) (*[]translator.TranslationField, error) {
	return s.Repository.AdministrativeAllTranslations(ctx, adminID)
}

func (s *LocationServ) AdministrativeBatchTranslations(
	ctx context.Context,
	adminIDs map[int]string,
) (map[utils.TranslateMapKey]string, error) {
	return s.Repository.AdministrativeBatchTranslations(ctx, adminIDs)
}
