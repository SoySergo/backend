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

type socialAccountRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewSocialAccountRepository(db *database.PostgresDB, logger *zap.Logger) authDomain.SocialAccountRepository {
	return &socialAccountRepository{
		db:     db,
		logger: logger,
	}
}

func (r *socialAccountRepository) Create(ctx context.Context, account *authDomain.SocialAccount) error {
	query := `
		INSERT INTO social_accounts (user_id, provider, provider_id, email, created_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	account.CreatedAt = time.Now()

	err := r.db.Pool.QueryRow(ctx, query,
		account.UserID,
		account.Provider,
		account.ProviderID,
		account.Email,
		account.CreatedAt,
	).Scan(&account.ID)

	if err != nil {
		r.logger.Error("Failed to create social account",
			zap.Error(err),
			zap.Int("user_id", account.UserID),
			zap.String("provider", account.Provider),
		)
		return errors.NewDatabaseError(err, "Failed to create social account")
	}

	return nil
}

func (r *socialAccountRepository) GetByProviderAndID(ctx context.Context, provider, providerID string) (*authDomain.SocialAccount, error) {
	query := `
		SELECT id, user_id, provider, provider_id, email, created_at
		FROM social_accounts
		WHERE provider = $1 AND provider_id = $2`

	account := &authDomain.SocialAccount{}
	err := r.db.Pool.QueryRow(ctx, query, provider, providerID).Scan(
		&account.ID,
		&account.UserID,
		&account.Provider,
		&account.ProviderID,
		&account.Email,
		&account.CreatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("Social account not found")
		}
		r.logger.Error("Failed to get social account",
			zap.Error(err),
			zap.String("provider", provider),
			zap.String("provider_id", providerID),
		)
		return nil, errors.NewDatabaseError(err, "Failed to get social account")
	}

	return account, nil
}

func (r *socialAccountRepository) GetByUserID(ctx context.Context, userID int) ([]*authDomain.SocialAccount, error) {
	query := `
		SELECT id, user_id, provider, provider_id, email, created_at
		FROM social_accounts
		WHERE user_id = $1`

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		r.logger.Error("Failed to get social accounts by user ID",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		return nil, errors.NewDatabaseError(err, "Failed to get social accounts")
	}
	defer rows.Close()

	var accounts []*authDomain.SocialAccount
	for rows.Next() {
		account := &authDomain.SocialAccount{}
		err := rows.Scan(
			&account.ID,
			&account.UserID,
			&account.Provider,
			&account.ProviderID,
			&account.Email,
			&account.CreatedAt,
		)
		if err != nil {
			r.logger.Error("Failed to scan social account",
				zap.Error(err),
			)
			return nil, errors.NewDatabaseError(err, "Failed to scan social account")
		}
		accounts = append(accounts, account)
	}

	if err = rows.Err(); err != nil {
		r.logger.Error("Error iterating social accounts",
			zap.Error(err),
		)
		return nil, errors.NewDatabaseError(err, "Error iterating social accounts")
	}

	return accounts, nil
}
