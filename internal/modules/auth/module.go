package authModule

import (
	"github.com/SoySergo/backend/internal/database"
	"github.com/SoySergo/backend/internal/middlewares"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"

	authHttpHandler "github.com/SoySergo/backend/internal/modules/auth/handler/http"
	authRepository "github.com/SoySergo/backend/internal/modules/auth/repository"
	authService "github.com/SoySergo/backend/internal/modules/auth/service"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AuthModule struct {
	Handler *authHttpHandler.AuthHandler
}

func NewAuthModule(
	app *fiber.App,
	db *database.PostgresDB,
	userService userDomain.UserService,
	logger *zap.Logger,
	googleClientID string,
	facebookAppID string,
	authMiddleware *middlewares.AuthMiddleware,
	jwtService jwtUtils.JWTService,
	api fiber.Router,
) *AuthModule {
	// Repositories
	refreshTokenRepo := authRepository.NewRefreshTokenRepository(db, logger)
	socialAccountRepo := authRepository.NewSocialAccountRepository(db, logger)

	// Services
	passwordService := authService.NewPasswordService(logger)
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

	// Register routes
	authHandler.RegisterRoutes(authMiddleware, api)

	return &AuthModule{
		Handler: authHandler,
	}
}
