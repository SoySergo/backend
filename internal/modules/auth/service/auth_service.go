package authService

import (
	"context"
	"time"

	"github.com/SoySergo/backend/internal/errors"
	authDomain "github.com/SoySergo/backend/internal/modules/auth/domain"
	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	jwtUtils "github.com/SoySergo/backend/internal/utils/jwt_utils"
	"go.uber.org/zap"
)

type authService struct {
	userService       userDomain.UserService
	refreshTokenRepo  authDomain.RefreshTokenRepository
	socialAccountRepo authDomain.SocialAccountRepository
	jwtService        jwtUtils.JWTService
	passwordService   authDomain.PasswordService
	socialService     authDomain.SocialService
	logger            *zap.Logger
}

func NewAuthService(
	userService userDomain.UserService,
	refreshTokenRepo authDomain.RefreshTokenRepository,
	socialAccountRepo authDomain.SocialAccountRepository,
	jwtService jwtUtils.JWTService,
	passwordService authDomain.PasswordService,
	socialService authDomain.SocialService,
	logger *zap.Logger,
) authDomain.AuthService {
	return &authService{
		userService:       userService,
		refreshTokenRepo:  refreshTokenRepo,
		socialAccountRepo: socialAccountRepo,
		jwtService:        jwtService,
		passwordService:   passwordService,
		socialService:     socialService,
		logger:            logger,
	}
}

func (s *authService) Register(ctx context.Context, req *authDomain.RegisterRequest) (*authDomain.TokenResponse, error) {
	s.logger.Info("Starting user registration",
		zap.String("email", req.Email),
	)

	// Проверим, существует ли пользователь
	existingUser, err := s.userService.GetByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, errors.ErrEmptyResult) {
		s.logger.Error("Failed to check existing user",
			zap.Error(err),
			zap.String("email", req.Email),
		)
		return nil, err
	}

	if existingUser != nil {
		s.logger.Warn("User already exists",
			zap.String("email", req.Email),
		)
		return nil, errors.NewBadRequestError(nil, "User with this email already exists")
	}

	// Хешируем пароль
	hashedPassword, err := s.passwordService.HashPassword(req.Password)
	if err != nil {
		s.logger.Error("Failed to hash password",
			zap.Error(err),
		)
		return nil, errors.NewInternalError(err, "Failed to process password")
	}

	// Создаем пользователя
	user := &userDomain.User{
		Email:    req.Email,
		Password: hashedPassword,
		Role:     authDomain.RoleUser,
	}

	createdUser, err := s.userService.Create(ctx, user)
	if err != nil {
		s.logger.Error("Failed to create user",
			zap.Error(err),
			zap.String("email", req.Email),
		)
		return nil, err
	}

	// Генерируем токены
	accessToken, refreshToken, expiresIn, err := s.jwtService.GenerateTokens(
		createdUser.ID,
		createdUser.Email,
		createdUser.Role,
	)
	if err != nil {
		s.logger.Error("Failed to generate tokens",
			zap.Error(err),
			zap.Int("user_id", createdUser.ID),
		)
		return nil, errors.NewInternalError(err, "Failed to generate tokens")
	}

	// Сохраняем refresh token
	err = s.saveRefreshToken(ctx, createdUser.ID, refreshToken)
	if err != nil {
		s.logger.Error("Failed to save refresh token",
			zap.Error(err),
			zap.Int("user_id", createdUser.ID),
		)
		return nil, err
	}

	s.logger.Info("User registered successfully",
		zap.Int("user_id", createdUser.ID),
		zap.String("email", createdUser.Email),
	)

	return &authDomain.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         createdUser,
	}, nil
}

func (s *authService) Login(ctx context.Context, req *authDomain.LoginRequest) (*authDomain.TokenResponse, error) {
	s.logger.Info("Starting user login",
		zap.String("email", req.Email),
	)

	// Получаем пользователя
	user, err := s.userService.GetByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, errors.ErrEmptyResult) {
			s.logger.Warn("User not found during login",
				zap.String("email", req.Email),
			)
			return nil, errors.NewUnauthorizedError(nil, "Invalid email or password")
		}
		s.logger.Error("Failed to get user during login",
			zap.Error(err),
			zap.String("email", req.Email),
		)
		return nil, err
	}

	// Проверяем пароль
	if !s.passwordService.CheckPassword(req.Password, user.Password) {
		s.logger.Warn("Invalid password during login",
			zap.String("email", req.Email),
		)
		return nil, errors.NewUnauthorizedError(nil, "Invalid email or password")
	}

	// Удаляем старые refresh токены
	// err = s.refreshTokenRepo.DeleteByUserID(ctx, user.ID)
	// if err != nil {
	// 	s.logger.Error("Failed to delete old refresh tokens",
	// 		zap.Error(err),
	// 		zap.Int("user_id", user.ID),
	// 	)
	// }

	// Генерируем новые токены
	accessToken, refreshToken, expiresIn, err := s.jwtService.GenerateTokens(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		s.logger.Error("Failed to generate tokens during login",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, errors.NewInternalError(err, "Failed to generate tokens")
	}

	// Сохраняем refresh token
	err = s.saveRefreshToken(ctx, user.ID, refreshToken)
	if err != nil {
		s.logger.Error("Failed to save refresh token during login",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, err
	}

	s.logger.Info("User logged in successfully",
		zap.Int("user_id", user.ID),
		zap.String("email", user.Email),
	)

	return &authDomain.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil
}

func (s *authService) RefreshToken(ctx context.Context, req *authDomain.RefreshTokenRequest) (*authDomain.TokenResponse, error) {
	s.logger.Info("Starting token refresh")

	// Проверяем refresh token
	_, err := s.jwtService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		s.logger.Warn("Invalid refresh token",
			zap.Error(err),
		)
		return nil, errors.NewUnauthorizedError(err, "Invalid refresh token")
	}

	// Проверяем, существует ли token в базе
	storedToken, err := s.refreshTokenRepo.GetByToken(ctx, req.RefreshToken)
	if err != nil {
		if errors.Is(err, errors.ErrEmptyResult) {
			s.logger.Warn("Refresh token not found in database")
			return nil, errors.NewUnauthorizedError(nil, "Invalid refresh token")
		}
		s.logger.Error("Failed to get refresh token from database",
			zap.Error(err),
		)
		return nil, err
	}

	// Получаем пользователя
	user, err := s.userService.GetByID(ctx, storedToken.UserID)
	if err != nil {
		s.logger.Error("Failed to get user during token refresh",
			zap.Error(err),
			zap.Int("user_id", storedToken.UserID),
		)
		return nil, err
	}

	// Удаляем старый refresh token
	err = s.refreshTokenRepo.DeleteByToken(ctx, req.RefreshToken)
	if err != nil {
		s.logger.Error("Failed to delete old refresh token",
			zap.Error(err),
		)
	}

	// Генерируем новые токены
	accessToken, newRefreshToken, expiresIn, err := s.jwtService.GenerateTokens(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		s.logger.Error("Failed to generate new tokens",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, errors.NewInternalError(err, "Failed to generate tokens")
	}

	// Сохраняем новый refresh token
	err = s.saveRefreshToken(ctx, user.ID, newRefreshToken)
	if err != nil {
		s.logger.Error("Failed to save new refresh token",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, err
	}

	s.logger.Info("Token refreshed successfully",
		zap.Int("user_id", user.ID),
	)

	return &authDomain.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil
}

func (s *authService) GoogleAuth(ctx context.Context, accessToken string) (*authDomain.TokenResponse, error) {
	s.logger.Info("Starting Google authentication")

	// Получаем информацию о пользователе из Google
	googleUser, err := s.socialService.GetGoogleUserInfo(accessToken)
	if err != nil {
		s.logger.Error("Failed to get Google user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to get user info from Google")
	}

	// Проверяем, есть ли связанный аккаунт
	socialAccount, err := s.socialAccountRepo.GetByProviderAndID(ctx, "google", googleUser.ID)
	if err != nil && !errors.Is(err, errors.ErrEmptyResult) {
		s.logger.Error("Failed to get social account",
			zap.Error(err),
		)
		return nil, err
	}

	var user *userDomain.User

	if socialAccount != nil {
		// Пользователь уже существует
		user, err = s.userService.GetByID(ctx, socialAccount.UserID)
		if err != nil {
			s.logger.Error("Failed to get user by social account",
				zap.Error(err),
				zap.Int("user_id", socialAccount.UserID),
			)
			return nil, err
		}
	} else {
		// Проверяем, есть ли пользователь с таким email
		existingUser, err := s.userService.GetByEmail(ctx, googleUser.Email)
		if err != nil && !errors.Is(err, errors.ErrEmptyResult) {
			s.logger.Error("Failed to check existing user by email",
				zap.Error(err),
				zap.String("email", googleUser.Email),
			)
			return nil, err
		}

		if existingUser != nil {
			// Связываем существующий аккаунт
			user = existingUser
		} else {
			// Создаем нового пользователя
			newUser := &userDomain.User{
				Email:    googleUser.Email,
				Role:     authDomain.RoleUser,
				Password: "", // Для социальных аккаунтов пароль не нужен
			}

			user, err = s.userService.Create(ctx, newUser)
			if err != nil {
				s.logger.Error("Failed to create user for Google auth",
					zap.Error(err),
					zap.String("email", googleUser.Email),
				)
				return nil, err
			}
		}

		// Создаем связь с социальным аккаунтом
		socialAccount = &authDomain.SocialAccount{
			UserID:     user.ID,
			Provider:   "google",
			ProviderID: googleUser.ID,
			Email:      googleUser.Email,
		}

		err = s.socialAccountRepo.Create(ctx, socialAccount)
		if err != nil {
			s.logger.Error("Failed to create social account",
				zap.Error(err),
				zap.Int("user_id", user.ID),
			)
			return nil, err
		}
	}

	// Удаляем старые refresh токены
	err = s.refreshTokenRepo.DeleteByUserID(ctx, user.ID)
	if err != nil {
		s.logger.Error("Failed to delete old refresh tokens",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
	}

	// Генерируем токены
	accessTokenJWT, refreshToken, expiresIn, err := s.jwtService.GenerateTokens(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		s.logger.Error("Failed to generate tokens for Google auth",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, errors.NewInternalError(err, "Failed to generate tokens")
	}

	// Сохраняем refresh token
	err = s.saveRefreshToken(ctx, user.ID, refreshToken)
	if err != nil {
		s.logger.Error("Failed to save refresh token for Google auth",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, err
	}

	s.logger.Info("Google authentication successful",
		zap.Int("user_id", user.ID),
		zap.String("email", user.Email),
	)

	return &authDomain.TokenResponse{
		AccessToken:  accessTokenJWT,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil
}

func (s *authService) FacebookAuth(ctx context.Context, accessToken string) (*authDomain.TokenResponse, error) {
	s.logger.Info("Starting Facebook authentication")

	// Получаем информацию о пользователе из Facebook
	facebookUser, err := s.socialService.GetFacebookUserInfo(accessToken)
	if err != nil {
		s.logger.Error("Failed to get Facebook user info",
			zap.Error(err),
		)
		return nil, errors.NewExternalError(err, "Failed to get user info from Facebook")
	}

	// Проверяем, есть ли связанный аккаунт
	socialAccount, err := s.socialAccountRepo.GetByProviderAndID(ctx, "facebook", facebookUser.ID)
	if err != nil && !errors.Is(err, errors.ErrEmptyResult) {
		s.logger.Error("Failed to get social account",
			zap.Error(err),
		)
		return nil, err
	}

	var user *userDomain.User

	if socialAccount != nil {
		// Пользователь уже существует
		user, err = s.userService.GetByID(ctx, socialAccount.UserID)
		if err != nil {
			s.logger.Error("Failed to get user by social account",
				zap.Error(err),
				zap.Int("user_id", socialAccount.UserID),
			)
			return nil, err
		}
	} else {
		// Проверяем, есть ли пользователь с таким email
		var existingUser *userDomain.User
		if facebookUser.Email != "" {
			existingUser, err = s.userService.GetByEmail(ctx, facebookUser.Email)
			if err != nil && !errors.Is(err, errors.ErrEmptyResult) {
				s.logger.Error("Failed to check existing user by email",
					zap.Error(err),
					zap.String("email", facebookUser.Email),
				)
				return nil, err
			}
		}

		if existingUser != nil {
			// Связываем существующий аккаунт
			user = existingUser
		} else {
			// Создаем нового пользователя
			newUser := &userDomain.User{
				Email:    facebookUser.Email,
				Role:     authDomain.RoleUser,
				Password: "", // Для социальных аккаунтов пароль не нужен
			}

			user, err = s.userService.Create(ctx, newUser)
			if err != nil {
				s.logger.Error("Failed to create user for Facebook auth",
					zap.Error(err),
					zap.String("email", facebookUser.Email),
				)
				return nil, err
			}
		}

		// Создаем связь с социальным аккаунтом
		socialAccount = &authDomain.SocialAccount{
			UserID:     user.ID,
			Provider:   "facebook",
			ProviderID: facebookUser.ID,
			Email:      facebookUser.Email,
		}

		err = s.socialAccountRepo.Create(ctx, socialAccount)
		if err != nil {
			s.logger.Error("Failed to create social account",
				zap.Error(err),
				zap.Int("user_id", user.ID),
			)
			return nil, err
		}
	}

	// Удаляем старые refresh токены
	err = s.refreshTokenRepo.DeleteByUserID(ctx, user.ID)
	if err != nil {
		s.logger.Error("Failed to delete old refresh tokens",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
	}

	// Генерируем токены
	accessTokenJWT, refreshToken, expiresIn, err := s.jwtService.GenerateTokens(
		user.ID,
		user.Email,
		user.Role,
	)
	if err != nil {
		s.logger.Error("Failed to generate tokens for Facebook auth",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, errors.NewInternalError(err, "Failed to generate tokens")
	}

	// Сохраняем refresh token
	err = s.saveRefreshToken(ctx, user.ID, refreshToken)
	if err != nil {
		s.logger.Error("Failed to save refresh token for Facebook auth",
			zap.Error(err),
			zap.Int("user_id", user.ID),
		)
		return nil, err
	}

	s.logger.Info("Facebook authentication successful",
		zap.Int("user_id", user.ID),
		zap.String("email", user.Email),
	)

	return &authDomain.TokenResponse{
		AccessToken:  accessTokenJWT,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string, userID int) error {

	// Проверяем refresh token
	_, err := s.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		s.logger.Warn("Invalid refresh token",
			zap.Error(err),
		)
		return errors.NewUnauthorizedError(err, "Invalid refresh token")
	}

	s.logger.Info("Starting user logout",
		zap.Int("user_id", userID),
	)

	// Удаляем все refresh токены пользователя
	err = s.refreshTokenRepo.DeleteByToken(ctx, refreshToken)
	if err != nil {
		s.logger.Error("Failed to delete refresh tokens during logout",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		return err
	}

	s.logger.Info("User logged out successfully",
		zap.Int("user_id", userID),
	)

	return nil
}

func (s *authService) GetUserByID(ctx context.Context, userID int) (*userDomain.User, error) {
	return s.userService.GetByID(ctx, userID)
}

func (s *authService) saveRefreshToken(ctx context.Context, userID int, token string) error {
	refreshToken := &authDomain.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 7 дней
	}

	return s.refreshTokenRepo.Create(ctx, refreshToken)
}
