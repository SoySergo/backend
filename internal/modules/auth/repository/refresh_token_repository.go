package authRepository

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	"github.com/jackc/pgx/v5"

	"go.uber.org/zap"
)

type refreshTokenRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewRefreshTokenRepository(db *database.PostgresDB, logger *zap.Logger) authDomain.RefreshTokenRepository {
	return &refreshTokenRepository{
		db:     db,
		logger: logger,
	}
}

func (r *refreshTokenRepository) Create(ctx context.Context, token *authDomain.RefreshToken) error {
	query := `
		INSERT INTO refresh_tokens (user_id, token, expires_at, created_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	token.CreatedAt = time.Now()

	err := r.db.Pool.QueryRow(ctx, query,
		token.UserID,
		token.Token,
		token.ExpiresAt,
		token.CreatedAt,
	).Scan(&token.ID)

	if err != nil {
		r.logger.Error("Failed to create refresh token",
			zap.Error(err),
			zap.Int("user_id", token.UserID),
		)
		return errors.NewDatabaseError(err, "Failed to create refresh token")
	}

	return nil
}

func (r *refreshTokenRepository) GetByToken(ctx context.Context, token string) (*authDomain.RefreshToken, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at
		FROM refresh_tokens
		WHERE token = $1 AND expires_at > NOW()`

	refreshToken := &authDomain.RefreshToken{}
	err := r.db.Pool.QueryRow(ctx, query, token).Scan(
		&refreshToken.ID,
		&refreshToken.UserID,
		&refreshToken.Token,
		&refreshToken.ExpiresAt,
		&refreshToken.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("Refresh token not found or expired")
		}
		r.logger.Error("Failed to get refresh token",
			zap.Error(err),
		)
		return nil, errors.NewDatabaseError(err, "Failed to get refresh token")
	}

	return refreshToken, nil
}

func (r *refreshTokenRepository) DeleteByUserID(ctx context.Context, userID int) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`

	_, err := r.db.Pool.Exec(ctx, query, userID)
	if err != nil {
		r.logger.Error("Failed to delete refresh tokens by user ID",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		return errors.NewDatabaseError(err, "Failed to delete refresh tokens")
	}

	return nil
}

func (r *refreshTokenRepository) DeleteByToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = $1`

	_, err := r.db.Pool.Exec(ctx, query, token)
	if err != nil {
		r.logger.Error("Failed to delete refresh token",
			zap.Error(err),
		)
		return errors.NewDatabaseError(err, "Failed to delete refresh token")
	}

	return nil
}

func (r *refreshTokenRepository) CleanExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at <= NOW()`

	result, err := r.db.Pool.Exec(ctx, query)
	if err != nil {
		r.logger.Error("Failed to clean expired refresh tokens",
			zap.Error(err),
		)
		return errors.NewDatabaseError(err, "Failed to clean expired refresh tokens")
	}

	r.logger.Info("Expired refresh tokens cleaned",
		zap.Int64("deleted_count", result.RowsAffected()),
	)

	return nil
}
