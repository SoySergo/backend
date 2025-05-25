package authHttpHandler

import (
	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

type AuthHandler struct {
	app         *fiber.App
	authService authDomain.AuthService
	validator   *validator.Validate
	logger      *zap.Logger
}

func NewAuthHandler(app *fiber.App, authService authDomain.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		app:         app,
		authService: authService,
		validator:   validator.New(),
		logger:      logger,
	}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body domain.RegisterRequest true "Registration data"
// @Success 201 {object} domain.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req authDomain.RegisterRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Invalid request body for registration",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewBadRequestError(err, "Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn("Validation failed for registration",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewValidationError(err, "Validation failed"))
	}

	tokenResponse, err := h.authService.Register(c.Context(), &req)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(tokenResponse)
}

// Login godoc
// @Summary Login user
// @Description Login user with email and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body domain.LoginRequest true "Login data"
// @Success 200 {object} domain.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req authDomain.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Invalid request body for login",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewBadRequestError(err, "Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn("Validation failed for login",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewValidationError(err, "Validation failed"))
	}

	tokenResponse, err := h.authService.Login(c.Context(), &req)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(tokenResponse)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body domain.RefreshTokenRequest true "Refresh token data"
// @Success 200 {object} domain.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req authDomain.RefreshTokenRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Invalid request body for token refresh",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewBadRequestError(err, "Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn("Validation failed for token refresh",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewValidationError(err, "Validation failed"))
	}

	tokenResponse, err := h.authService.RefreshToken(c.Context(), &req)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(tokenResponse)
}

// GoogleAuth godoc
// @Summary Authenticate with Google
// @Description Authenticate user using Google OAuth token
// @Tags auth
// @Accept json
// @Produce json
// @Param access_token query string true "Google access token"
// @Success 200 {object} domain.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/google [get]
func (h *AuthHandler) GoogleAuth(c *fiber.Ctx) error {
	accessToken := c.Query("access_token")
	if accessToken == "" {
		return h.app.ErrorHandler(c, errors.NewBadRequestError(nil, "Access token is required"))
	}

	tokenResponse, err := h.authService.GoogleAuth(c.Context(), accessToken)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(tokenResponse)
}

// FacebookAuth godoc
// @Summary Authenticate with Facebook
// @Description Authenticate user using Facebook OAuth token
// @Tags auth
// @Accept json
// @Produce json
// @Param access_token query string true "Facebook access token"
// @Success 200 {object} domain.TokenResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/facebook [get]
func (h *AuthHandler) FacebookAuth(c *fiber.Ctx) error {
	accessToken := c.Query("access_token")
	if accessToken == "" {
		return h.app.ErrorHandler(c, errors.NewBadRequestError(nil, "Access token is required"))
	}

	tokenResponse, err := h.authService.FacebookAuth(c.Context(), accessToken)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(tokenResponse)
}

// Logout godoc
// @Summary Logout user
// @Description Logout user and invalidate refresh tokens
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SuccessResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(int)
	var req authDomain.RefreshTokenRequest

	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Invalid request body for token refresh",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewBadRequestError(err, "Invalid request body"))
	}

	if err := h.validator.Struct(&req); err != nil {
		h.logger.Warn("Validation failed for token refresh",
			zap.Error(err),
		)
		return h.app.ErrorHandler(c, errors.NewValidationError(err, "Validation failed"))
	}

	err := h.authService.Logout(c.Context(), req.RefreshToken, userID)
	if err != nil {
		return h.app.ErrorHandler(c, err)
	}

	return c.JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}
