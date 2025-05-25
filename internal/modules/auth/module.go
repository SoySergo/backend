package authModule

import (
	"time"

	"github.com/SoySergo/backend/internal/database"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	authHttpHandler "github.com/SoySergo/backend/internal/modules/auth/handler/http"
	authMiddleware "github.com/SoySergo/backend/internal/modules/auth/middleware"
	authRepository "github.com/SoySergo/backend/internal/modules/auth/repository"
	authService "github.com/SoySergo/backend/internal/modules/auth/service"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AuthModule struct {
	Handler    *authHttpHandler.AuthHandler
	Middleware *authMiddleware.AuthMiddleware
	Service    authDomain.AuthService
}

func NewAuthModule(
	app *fiber.App,
	db *database.PostgresDB,
	userService userDomain.UserService,
	logger *zap.Logger,
	accessTokenTTL time.Duration,
	refreshTokenTTL time.Duration,
	jwtSecret string,
	googleClientID string,
	facebookAppID string,
) *AuthModule {
	// Repositories
	refreshTokenRepo := authRepository.NewRefreshTokenRepository(db, logger)
	socialAccountRepo := authRepository.NewSocialAccountRepository(db, logger)

	// Services
	passwordService := authService.NewPasswordService(logger)
	jwtService := authService.NewJWTService(jwtSecret, accessTokenTTL, refreshTokenTTL, logger)
	socialService := authService.NewSocialService(logger)

	authSvc := authService.NewAuthService(
		userService,
		refreshTokenRepo,
		socialAccountRepo,
		jwtService,
		passwordService,
		socialService,
		logger,
	)

	// Handlers and Middleware
	authHandler := authHttpHandler.NewAuthHandler(app, authSvc, logger)
	authMdw := authMiddleware.NewAuthMiddleware(jwtService, logger)

	// Register routes
	authHandler.RegisterRoutes(authMdw)

	return &AuthModule{
		Handler:    authHandler,
		Middleware: authMdw,
		Service:    authSvc,
	}
}

func (m *AuthModule) GetMiddleware() *authMiddleware.AuthMiddleware {
	return m.Middleware
}
