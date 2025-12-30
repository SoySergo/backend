package residentEstateRepoDB

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/SoySergo/backend/internal/metrics"
	residentEstateDomain "github.com/SoySergo/backend/internal/modules/resident_estate/domain"

	"github.com/jackc/pgx/v5"

	"go.uber.org/zap"
)

func (r *ResidentEstateRepo) SaveBatch(ctx context.Context, objects []residentEstateDomain.ResidentEstatePrepare) error {

	const operation = "attributes.InsertTranslations"
	start := time.Now()
	r.logger.Debug("ResidentEstate.Repository.SaveBatch", zap.Int("Start save length attributes: ", len(objects)))

	// Начинаем транзакцию
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		r.logger.Error("не удалось начать транзакцию",
			zap.Error(err),
			zap.String("operation", operation))
		metrics.ObserveError("DATABASE", operation)
		return errors.NewDatabaseError(err, "ошибка начала транзакции")
	}
	defer tx.Rollback(ctx)

	estateBatch := &pgx.Batch{}

	queryInsertEstate := `INSERT INTO resident_estate (
    id, owner_id, category_id, country_id, region_id, province_id, city_id,
    district_id, neighborhood_id, street, house, is_house_visible, transport,
    location, slug, title, price, area, rooms, floor, floors, house_type_id,
    link, date_create, date_update
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13,
    ST_SetSRID(ST_MakePoint($14, $15), 4326), $16, $17, $18, $19, $20, $21, $22,
    $23, $24, $25, $26
)`

	for _, obj := range objects {
		// Сериализуем Title
		// titleMap := make(map[string]string)
		// for _, v := range obj.Title {
		// 	titleMap[v.Language] = v.Name
		// }

		titleJson, err := json.Marshal(obj.Title)
		if err != nil {
			return errors.NewValidationError(err, "Error serialize title")
		}

		lon, lat := obj.Location[0], obj.Location[1]

		var transportJson []byte
		if obj.Transport != nil {
			transportJson, _ = json.Marshal(obj.Transport)
		} else {
			transportJson = nil
		}

		// r.logger.Debug("SaveBatch", zap.Int("HouseTypeID: ", obj.HouseTypeId))
		houseTypeID := 0 // Покачто для всех объектов 0, позже добавлю типы домов и условие сделаю

		estateBatch.Queue(queryInsertEstate,
			obj.Id, obj.OwnerID, obj.CategoryID, obj.CountryID, obj.RegionID,
			obj.ProvinceID, obj.CityID, obj.DistrictID, obj.NeighborhoodID,
			obj.Street, obj.House, obj.IsHouseVisible, transportJson,
			lon, lat, obj.Slug, titleJson, obj.Price, obj.Area, obj.Rooms, obj.Floor,
			obj.Floors, houseTypeID, obj.Link, obj.DateCreate, obj.DateUpdate,
		)
	}

	br := tx.SendBatch(ctx, estateBatch)

	for _, obj := range objects {
		_, err := br.Exec()
		if err != nil {
			return errors.NewDatabaseError(
				err,
				fmt.Sprintf("Error insert resident estate with batch. EstateID: %v", obj.Id))
		}
	}

	// Закрыть batch ДО начала следующего SendBatch
	if err := br.Close(); err != nil {
		return errors.NewDatabaseError(err, "Ошибка закрытия первого batch")
	}

	// Связанные таблицы
	relatedBatch := &pgx.Batch{}

	for _, obj := range objects {
		// Attributes
		for _, attrId := range obj.AttributeIDS {
			relatedBatch.Queue(`INSERT INTO attributes_resident_estate (attributes_id, resident_estate_id) VALUES ($1, $2)`,
				attrId, obj.Id)
		}

		// Media
		for _, media := range obj.Media {
			relatedBatch.Queue(`INSERT INTO media_resident_estate (
            type, size, width, height, idx, url, web_url, resident_estate_id
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				media.Type, media.Size, media.Width, media.Height, media.Idx,
				media.Url, media.WebUrl, obj.Id)
		}

		// Description (Оригинал es)
		relatedBatch.Queue(`INSERT INTO resident_estate_description_translate (
        resident_estate_id, language, name
    ) VALUES ($1, $2, $3)`,
			obj.Id, "es", obj.Description)

		// SEO
		// r.logger.Debug("Add seo to save batch", zap.String("DESCRIPTION", ))

		for lang, title := range obj.SeoTitles {

			relatedBatch.Queue(`INSERT INTO seo_estate (
            resident_estate_id, language, title, description
        ) VALUES ($1, $2, $3, $4)`,
				obj.Id, lang, title, obj.SeoDescriptions[lang])
		}

		// for _, field := range obj.SeoDescriptions {
		// 	relatedBatch.Queue(`INSERT INTO seo_estate (
		//     resident_estate_id, language, title, description
		// ) VALUES ($1, $2, $3, $4)`,
		// 		obj.Id, field.Language, field.Name, obj.Description)
		// }
	}

	br2 := tx.SendBatch(ctx, relatedBatch)

	for i := 0; i < relatedBatch.Len(); i++ {
		_, err := br2.Exec()
		if err != nil {
			return errors.NewDatabaseError(
				err,
				"Error inserting linked table. Resident estate with batch")
		}
	}

	// Закрываем ДО commit
	if err := br2.Close(); err != nil {
		return errors.NewDatabaseError(err, "Ошибка закрытия второго batch")
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("ошибка коммита транзакции: %w", err)
	}

	metrics.ObserveDBQuery(operation, time.Since(start), nil)

	return nil
}
