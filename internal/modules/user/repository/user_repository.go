package userRepository

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/errors"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type userRepository struct {
	db     *database.PostgresDB
	logger *zap.Logger
}

func NewUserRepository(db *database.PostgresDB, logger *zap.Logger) userDomain.UserRepository {
	return &userRepository{
		db:     db,
		logger: logger,
	}
}

func (r *userRepository) Create(ctx context.Context, user *userDomain.User) (*userDomain.User, error) {
	query := `
		INSERT INTO users (email, password, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now
	user.IsActive = true

	err := r.db.Pool.QueryRow(ctx, query,
		user.Email,
		user.Password,
		user.Role,
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		r.logger.Error("Failed to create user",
			zap.Error(err),
			zap.String("email", user.Email),
		)
		return nil, errors.NewDatabaseError(err, "Failed to create user")
	}

	r.logger.Info("User created successfully",
		zap.Int("user_id", user.ID),
		zap.String("email", user.Email),
	)

	return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*userDomain.User, error) {
	query := `
		SELECT id, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1 AND is_active = true`

	user := &userDomain.User{}
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("User not found")
		}
		r.logger.Error("Failed to get user by ID",
			zap.Error(err),
			zap.Int("user_id", id),
		)
		return nil, errors.NewDatabaseError(err, "Failed to get user")
	}

	return user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*userDomain.User, error) {
	query := `
		SELECT id, email, password, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1 AND is_active = true`

	user := &userDomain.User{}
	err := r.db.Pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, errors.NewEmptyResultError("User not found")
		}
		r.logger.Error("Failed to get user by email",
			zap.Error(err),
			zap.String("email", email),
		)
		return nil, errors.NewDatabaseError(err, "Failed to get user")
	}

	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user *userDomain.User) error {
	query := `
		UPDATE users
		SET role = $2, is_active = $3, updated_at = $4
		WHERE id = $1`

	user.UpdatedAt = time.Now()

	result, err := r.db.Pool.Exec(ctx, query,
		user.ID,
		user.Role,
		user.IsActive,
		user.UpdatedAt,
	)

	if err != nil {
		r.logger.Error("Failed to update user",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return errors.NewDatabaseError(err, "Failed to update user")
	}

	if result.RowsAffected() == 0 {
		return errors.NewEmptyResultError("User not found")
	}

	r.logger.Info("User updated successfully",
		zap.Int("user_id", user.ID),
	)

	return nil
}

func (r *userRepository) Delete(ctx context.Context, id int) error {
	query := `UPDATE users SET is_active = false, updated_at = $2 WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, id, time.Now())
	if err != nil {
		r.logger.Error("Failed to delete user",
			zap.Error(err),
			zap.Int("user_id", id),
		)
		return errors.NewDatabaseError(err, "Failed to delete user")
	}

	if result.RowsAffected() == 0 {
		return errors.NewEmptyResultError("User not found")
	}

	r.logger.Info("User deleted successfully",
		zap.Int("user_id", id),
	)

	return nil
}
