package category

import (
	"github.com/SoySergo/backend/internal/database"
	categoryRepo "github.com/SoySergo/backend/internal/modules/category/repository"
	categoryServ "github.com/SoySergo/backend/internal/modules/category/service"
	"github.com/redis/go-redis/v9"

	"go.uber.org/zap"
)

func RegisterCategoryModule(db *database.PostgresDB,
	redis *redis.Client,
	logger *zap.Logger) categoryServ.CategoryService {
	repo := categoryRepo.NewCategoryRepository(db, redis, logger)
	service := categoryServ.NewCategoryService(repo, logger)

	return service
}
