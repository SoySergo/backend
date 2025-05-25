package authService

import (
	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type passwordService struct {
	logger *zap.Logger
}

func NewPasswordService(logger *zap.Logger) authDomain.PasswordService {
	return &passwordService{
		logger: logger,
	}
}

func (s *passwordService) HashPassword(password string) (string, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Failed to hash password",
			zap.Error(err),
		)
		return "", errors.NewInternalError(err, "Failed to hash password")
	}

	return string(hashedBytes), nil
}

func (s *passwordService) CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
