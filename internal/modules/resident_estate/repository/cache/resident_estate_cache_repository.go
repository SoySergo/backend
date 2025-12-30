package residentEstateRepositoryCache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	residentEstateModels "github.com/SoySergo/backend/internal/modules/resident_estate/domain/models"
	residentEstateDomainRepository "github.com/SoySergo/backend/internal/modules/resident_estate/domain/repository"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type ResidentEstateCacheRepo struct {
	redis  *redis.Client
	logger *zap.Logger
}

func NewCacheRepository(redis *redis.Client, logger *zap.Logger) residentEstateDomainRepository.CacheRepository {
	return &ResidentEstateCacheRepo{
		redis:  redis,
		logger: logger,
	}
}

func (r *ResidentEstateCacheRepo) GetRawEstate(ctx context.Context, estateID uint64) (
	*residentEstateModels.ResidentEstateBase, error,
) {
	// operation := "ResidentEstate.Repository.GetShortEstateDetails"
	var estate residentEstateModels.ResidentEstateBase

	cacheKey := fmt.Sprintf("residentestate:%d", estateID)

	cachedJSON, err := r.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		if err := json.Unmarshal([]byte(cachedJSON), &estate); err == nil {
			r.logger.Debug("cache hit", zap.String("key", cacheKey))
			return &estate, nil
		}
		r.logger.Warn("cache unmarshal failed", zap.Error(err))

	}

	return nil, nil
}

func (r *ResidentEstateCacheRepo) SaveRawEstate(ctx context.Context, estate residentEstateModels.ResidentEstateBase) error {
	cacheKey := fmt.Sprintf("residentestate:%d", *estate.ID)
	r.logger.Debug("Save Raw Estate to Cache", zap.Any("Estate", estate))

	jsonData, err := json.Marshal(estate)
	if err != nil {
		r.logger.Warn("failed to marshal estate", zap.Error(err))
		return err
	}

	err = r.redis.Set(ctx, cacheKey, jsonData, time.Hour*24*3).Err() // кэш на 30 дней
	if err != nil {
		r.logger.Warn("failed to set cache", zap.Error(err))
		return err
	}
	return nil

}

func (r *ResidentEstateCacheRepo) UpdateRawEstate(ctx context.Context, change residentEstateModels.ResidentEstateChange) error {
	if change.ID == 0 {
		return fmt.Errorf("empty estate ID")
	}

	cacheKey := fmt.Sprintf("residentestate:%d", change.ID)
	r.logger.Debug("Update Raw Estate in Cache", zap.Uint64("id", change.ID))

	// Получаем текущее состояние из Redis
	val, err := r.redis.Get(ctx, cacheKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			r.logger.Warn("estate not found in cache", zap.Uint64("id", change.ID))
			return errors.NewEmptyResultError("Not found in cache")
		}
		r.logger.Error("failed to get from cache", zap.Error(err))
		return err
	}

	var estate residentEstateModels.ResidentEstateBase
	if err := json.Unmarshal(val, &estate); err != nil {
		r.logger.Error("failed to unmarshal cached estate", zap.Error(err))
		return err
	}

	// Обновляем только непустые поля
	if change.OwnerID != nil {
		estate.OwnerID = *change.OwnerID
	}
	if change.CategoryID != nil {
		estate.CategoryID = *change.CategoryID
	}
	if change.CountryID != nil {
		estate.CountryID = *change.CountryID
	}
	if change.RegionID != nil {
		estate.RegionID = *change.RegionID
	}
	if change.ProvinceID != nil {
		estate.ProvinceID = *change.ProvinceID
	}
	if change.CityID != nil {
		estate.CityID = *change.CityID
	}
	if change.DistrictID != nil {
		estate.DistrictID = change.DistrictID
	}
	if change.NeighborhoodID != nil {
		estate.NeighborhoodID = change.NeighborhoodID
	}
	if change.Street != nil {
		estate.Street = *change.Street
	}
	if change.House != nil {
		estate.House = *change.House
	}
	if change.IsHouseVisible != nil {
		estate.IsHouseVisible = *change.IsHouseVisible
	}
	if change.Transport != nil {
		estate.Transport = *change.Transport
	}
	if change.Location != nil {
		estate.Location = *change.Location
	}
	if change.Slug != nil {
		estate.Slug = *change.Slug
	}
	if change.Title != nil {
		estate.Title = *change.Title
	}
	if change.Price != nil {
		estate.Price = *change.Price
	}
	if change.Area != nil {
		estate.Area = *change.Area
	}
	if change.Rooms != nil {
		estate.Rooms = *change.Rooms
	}
	if change.Floor != nil {
		estate.Floor = *change.Floor
	}
	if change.Floors != nil {
		estate.Floors = change.Floors
	}
	if change.HouseTypeID != nil {
		estate.HouseTypeID = change.HouseTypeID
	}
	if change.PreviewMedia != nil {
		estate.PreviewMedia = change.PreviewMedia
	}
	if change.DateUpdate != nil {
		estate.DateUpdate = change.DateUpdate
	} else {
		now := time.Now()
		estate.DateUpdate = &now
	}

	// Сохраняем обновлённый объект обратно в Redis
	newData, err := json.Marshal(estate)
	if err != nil {
		r.logger.Error("failed to marshal updated estate", zap.Error(err))
		return err
	}

	err = r.redis.Set(ctx, cacheKey, newData, time.Hour*24*3).Err()
	if err != nil {
		r.logger.Error("failed to set updated estate in cache", zap.Error(err))
		return err
	}

	return nil
}
