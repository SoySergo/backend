package authDomain

import (
	"context"
)

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *RefreshToken) error
	GetByToken(ctx context.Context, token string) (*RefreshToken, error)
	DeleteByUserID(ctx context.Context, userID int) error
	DeleteByToken(ctx context.Context, token string) error
	CleanExpired(ctx context.Context) error
}

type SocialAccountRepository interface {
	Create(ctx context.Context, account *SocialAccount) error
	GetByProviderAndID(ctx context.Context, provider, providerID string) (*SocialAccount, error)
	GetByUserID(ctx context.Context, userID int) ([]*SocialAccount, error)
}
