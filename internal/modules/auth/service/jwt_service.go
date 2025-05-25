package authService

import (
	"time"

	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

type jwtService struct {
	secretKey       []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	logger          *zap.Logger
}

func NewJWTService(secretKey string, accessTokenTTL, refreshTokenTTL time.Duration, logger *zap.Logger) authDomain.JWTService {
	return &jwtService{
		secretKey:       []byte(secretKey),
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		logger:          logger,
	}
}

type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

func (s *jwtService) GenerateTokens(userID int, email, role string) (accessToken, refreshToken string, expiresIn int64, err error) {
	now := time.Now()

	// Access Token
	accessClaims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Type:   "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	accessTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = accessTokenObj.SignedString(s.secretKey)
	if err != nil {
		s.logger.Error("Failed to sign access token",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		return "", "", 0, errors.NewInternalError(err, "Failed to generate access token")
	}

	// Refresh Token
	refreshClaims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Type:   "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err = refreshTokenObj.SignedString(s.secretKey)
	if err != nil {
		s.logger.Error("Failed to sign refresh token",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		return "", "", 0, errors.NewInternalError(err, "Failed to generate refresh token")
	}

	expiresIn = int64(s.accessTokenTTL.Seconds())

	return accessToken, refreshToken, expiresIn, nil
}

func (s *jwtService) ValidateAccessToken(tokenString string) (*authDomain.TokenClaims, error) {
	return s.validateToken(tokenString, "access")
}

func (s *jwtService) ValidateRefreshToken(tokenString string) (*authDomain.TokenClaims, error) {
	return s.validateToken(tokenString, "refresh")
}

func (s *jwtService) validateToken(tokenString, expectedType string) (*authDomain.TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.NewUnauthorizedError(nil, "Invalid signing method")
		}
		return s.secretKey, nil
	})

	if err != nil {
		s.logger.Warn("Failed to parse token",
			zap.Error(err),
		)
		return nil, errors.NewUnauthorizedError(err, "Invalid token")
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		s.logger.Warn("Invalid token claims")
		return nil, errors.NewUnauthorizedError(nil, "Invalid token")
	}

	if claims.Type != expectedType {
		s.logger.Warn("Invalid token type",
			zap.String("expected", expectedType),
			zap.String("actual", claims.Type),
		)
		return nil, errors.NewUnauthorizedError(nil, "Invalid token type")
	}

	return &authDomain.TokenClaims{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
		Type:   claims.Type,
	}, nil
}
