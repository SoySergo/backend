package authDomain

import (
	"context"

	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
)

type AuthService interface {
	Register(ctx context.Context, req *RegisterRequest) (*TokenResponse, error)
	Login(ctx context.Context, req *LoginRequest) (*TokenResponse, error)
	RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*TokenResponse, error)
	GoogleAuth(ctx context.Context, accessToken string) (*TokenResponse, error)
	FacebookAuth(ctx context.Context, accessToken string) (*TokenResponse, error)
	Logout(ctx context.Context, refreshToken string, userID int) error
	GetUserByID(ctx context.Context, userID int) (*userDomain.User, error)
}

type PasswordService interface {
	HashPassword(password string) (string, error)
	CheckPassword(password, hash string) bool
}

type SocialService interface {
	GetGoogleUserInfo(accessToken string) (*GoogleUserInfo, error)
	GetFacebookUserInfo(accessToken string) (*FacebookUserInfo, error)
}
