package residentEstateRepoDB

import (
	"context"
	"fmt"

	"github.com/SoySergo/backend/internal/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *ResidentEstateRepo) CreateDescription(ctx context.Context, estateID uint64, lang string, description *string) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO resident_estate_description_translate (resident_estate_id, language, name)
		VALUES ($1, $2, $3)
		ON CONFLICT (resident_estate_id, language) DO NOTHING
	`, estateID, lang, *description)

	if err != nil {
		// Проверка на foreign key violation (код 23503)
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
			return errors.NewNotFoundError(err, fmt.Sprintf("estate with id %d not found", estateID))
		}
		return errors.NewDatabaseError(err, "failed to insert description")
	}

	return nil
}
