package mediaRepository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	mediaDomain "github.com/SoySergo/backend/internal/modules/media/domain"
	mediaDomainRepository "github.com/SoySergo/backend/internal/modules/media/domain/repository"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type MediaRepo struct {
	db     *database.PostgresDB
	redis  *redis.Client
	logger *zap.Logger
}

func NewMediaRepository(db *database.PostgresDB, redis *redis.Client, logger *zap.Logger) mediaDomainRepository.MediaRepository {
	return &MediaRepo{db: db, redis: redis, logger: logger}
}

func (r *MediaRepo) GetAllMediasResidentEstateListing(ctx context.Context, estateIDs []uint64) (map[uint64]mediaDomain.AllMedia, error) {
	r.logger.Debug("start media")
	if len(estateIDs) == 0 {
		r.logger.Debug("len == 0 return")
		return make(map[uint64]mediaDomain.AllMedia), nil
	}

	result := make(map[uint64]mediaDomain.AllMedia)
	var missingIDs []uint64

	// 1. Проверяем кеш
	for _, estateID := range estateIDs {
		if cachedMedia, found := r.getMediaFromCache(ctx, estateID); found {
			result[estateID] = cachedMedia
		} else {
			missingIDs = append(missingIDs, estateID)
		}
	}

	r.logger.Debug("checking cache completed")

	// 2. Если есть недостающие ID, загружаем из БД
	if len(missingIDs) > 0 {
		dbMedias, err := r.loadMediaFromDB(ctx, missingIDs)
		if err != nil {
			return nil, err
		}

		// 3. Сохраняем в кеш и добавляем в результат
		for estateID, media := range dbMedias {
			r.setMediaToCache(ctx, estateID, media)
			result[estateID] = media
		}
		r.logger.Debug("saved to cache completed")

		// 4. Для ID которых не нашлось медиа, создаем пустые структуры
		if len(missingIDs) > 0 {
			for _, estateID := range missingIDs {
				if _, exists := result[estateID]; !exists {
					emptyMedia := mediaDomain.AllMedia{
						Photos: []mediaDomain.Media{},
						Plans:  []mediaDomain.Media{},
						Videos: []mediaDomain.Media{},
					}
					result[estateID] = emptyMedia
					r.setMediaToCache(ctx, estateID, emptyMedia)
				}
			}
		}
	}

	return result, nil

}

func (r *MediaRepo) loadMediaFromDB(ctx context.Context, estateIDs []uint64) (map[uint64]mediaDomain.AllMedia, error) {
	r.logger.Debug("start loadMediaFromDB")
	if len(estateIDs) == 0 {
		r.logger.Debug("len estateIds == 0")
		return make(map[uint64]mediaDomain.AllMedia), nil
	}

	// Строим IN условие для запроса
	placeholders := make([]string, len(estateIDs))
	args := make([]interface{}, len(estateIDs))
	for i, id := range estateIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}

	query := fmt.Sprintf(`
		SELECT 
			id,
			resident_estate_id,
			type,
			size,
			width,
			height,
			idx,
			url,
			web_url
		FROM media_resident_estate 
		WHERE resident_estate_id IN (%s)
		ORDER BY resident_estate_id, type, idx
	`, strings.Join(placeholders, ", "))

	rows, err := r.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, errors.NewDatabaseError(err, "failed to execute media query")
	}
	defer rows.Close()

	// Группируем медиа по estate_id
	mediaMap := make(map[uint64]mediaDomain.AllMedia)

	for rows.Next() {
		var id int
		var estateID uint64
		var mediaType, fileSize, originalUrl, webUrl string
		var width, height int16
		var sortIndex int8

		err := rows.Scan(
			&id,
			&estateID,
			&mediaType,
			&fileSize,
			&width,
			&height,
			&sortIndex,
			&originalUrl,
			&webUrl,
		)
		if err != nil {
			return nil, errors.NewInternalError(err, "failed to scan media row")
		}

		media := mediaDomain.Media{
			Type:   mediaType,
			Size:   fileSize,
			Width:  width,
			Height: height,
			Idx:    sortIndex,
			Url:    originalUrl,
			WebUrl: webUrl,
		}

		// Инициализируем структуру если её ещё нет
		if _, exists := mediaMap[estateID]; !exists {
			mediaMap[estateID] = mediaDomain.AllMedia{
				Photos: []mediaDomain.Media{},
				Plans:  []mediaDomain.Media{},
				Videos: []mediaDomain.Media{},
			}
		}

		// r.logger.Debug("grouped media")
		// Добавляем медиа в соответствующий слайс
		allMedia := mediaMap[estateID]
		switch mediaType {
		case "photo", "image":
			allMedia.Photos = append(allMedia.Photos, media)
		case "plan", "blueprint":
			allMedia.Plans = append(allMedia.Plans, media)
		case "video":
			allMedia.Videos = append(allMedia.Videos, media)
		}
		mediaMap[estateID] = allMedia
	}

	if err = rows.Err(); err != nil {
		return nil, errors.NewInternalError(err, "rows iteration error")
	}
	r.logger.Debug("finish load media from db")

	return mediaMap, nil
}

// getMediaFromCache получает медиа из кеша
func (r *MediaRepo) getMediaFromCache(ctx context.Context, estateID uint64) (mediaDomain.AllMedia, bool) {

	cacheKey := fmt.Sprintf("estate_media:%d", estateID)

	// Пример с Redis кешем
	cached, err := r.redis.Get(ctx, cacheKey).Result()
	if err != nil {
		return mediaDomain.AllMedia{}, false
	}

	var media mediaDomain.AllMedia
	if err := json.Unmarshal([]byte(cached), &media); err != nil {
		return mediaDomain.AllMedia{}, false
	}

	return media, true
}

// setMediaToCache сохраняет медиа в кеш
func (r *MediaRepo) setMediaToCache(ctx context.Context, estateID uint64, media mediaDomain.AllMedia) {

	cacheKey := fmt.Sprintf("estate_media:%d", estateID)

	data, err := json.Marshal(media)
	if err != nil {
		// Логируем ошибку, но не прерываем выполнение
		r.logger.Error("Error marshal media from cache", zap.Any("data", data), zap.Error(err))
		return
	}

	// Кешируем на 72 часа (3 дня)
	r.redis.Set(ctx, cacheKey, data, time.Hour*72)
}
