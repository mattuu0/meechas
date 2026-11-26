package service

import (
	"context"
	"time"

	"github.com/meecha/auth/model"
	"github.com/meecha/auth/repository"
)

// LoginResult は、ログイン成功時の結果。
type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
	UserID      string
}

// AuthService は、ログイン（外部トークンの検証と、アクセストークンの発行）を行う。
type AuthService struct {
	providers          map[string]IdentityProvider // 認証基盤の名前 → 検証処理
	identityRepository repository.IdentityRepository
	tokenIssuer        *TokenIssuer
}

// NewAuthService は AuthService を生成する。
// providers には、使える認証基盤を {名前: 検証処理} の形で渡す。
func NewAuthService(
	providers map[string]IdentityProvider,
	identityRepository repository.IdentityRepository,
	tokenIssuer *TokenIssuer,
) *AuthService {
	return &AuthService{
		providers:          providers,
		identityRepository: identityRepository,
		tokenIssuer:        tokenIssuer,
	}
}

// Login は、外部の認証基盤のトークンを検証し、meecha のアクセストークンを発行する。
func (service *AuthService) Login(ctx context.Context, providerName string, token string) (*LoginResult, error) {
	provider, found := service.providers[providerName]
	if !found {
		return nil, model.NewInvalidArgument("対応していない provider です")
	}

	providerUID, err := provider.Verify(ctx, token)
	if err != nil {
		return nil, err
	}

	// 外部アカウントに対応する内部ユーザー ID を取得する（初めてなら発行される）。
	identity, err := service.identityRepository.FindOrCreate(ctx, providerName, providerUID)
	if err != nil {
		return nil, err
	}

	accessToken, expiresAt, err := service.tokenIssuer.Issue(identity.UserID)
	if err != nil {
		return nil, err
	}
	return &LoginResult{AccessToken: accessToken, ExpiresAt: expiresAt, UserID: identity.UserID}, nil
}
