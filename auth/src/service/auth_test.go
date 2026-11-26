package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/meecha/auth/model"
)

const (
	testIssuer   = "meecha-auth"
	testAudience = "meecha-api"
)

// fakeIdentityRepository は、メモリ上で Identity を管理する偽物。
type fakeIdentityRepository struct {
	identities map[string]*model.Identity // キーは "provider/providerUID"
}

func (fake *fakeIdentityRepository) FindOrCreate(ctx context.Context, provider string, providerUID string) (*model.Identity, error) {
	key := provider + "/" + providerUID
	if identity, found := fake.identities[key]; found {
		return identity, nil
	}
	// 本物の DB が UUID を発行するのを真似て、連番の UUID 風の文字列を発行する。
	userID := fmt.Sprintf("00000000-0000-0000-0000-%012d", len(fake.identities)+1)
	identity := &model.Identity{UserID: userID, Provider: provider, ProviderUID: providerUID}
	fake.identities[key] = identity
	return identity, nil
}

// newTestAuthService は、dev プロバイダーだけを登録した AuthService と、検証用の公開鍵を返す。
func newTestAuthService(test *testing.T) (*AuthService, *rsa.PublicKey) {
	test.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		test.Fatalf("鍵の生成に失敗しました: %v", err)
	}

	service := NewAuthService(
		map[string]IdentityProvider{"dev": &DevProvider{}},
		&fakeIdentityRepository{identities: map[string]*model.Identity{}},
		NewTokenIssuer(privateKey, testIssuer, testAudience, time.Hour),
	)
	return service, &privateKey.PublicKey
}

// TestAuthService_Login_発行したトークンが検証できる は、
// 発行された JWT が公開鍵で検証でき、中身（sub / iss / aud / exp）が正しいことを確認する。
func TestAuthService_Login_発行したトークンが検証できる(test *testing.T) {
	service, publicKey := newTestAuthService(test)

	result, err := service.Login(context.Background(), "dev", "alice")
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v でした", err)
	}

	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(result.AccessToken, claims,
		func(token *jwt.Token) (any, error) { return publicKey, nil },
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(testIssuer),
		jwt.WithAudience(testAudience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		test.Fatalf("公開鍵でトークンを検証できることを期待しましたが、%v でした", err)
	}

	if claims.Subject != result.UserID {
		test.Errorf("sub が %s であることを期待しましたが、%s でした", result.UserID, claims.Subject)
	}
	if time.Until(claims.ExpiresAt.Time) < 59*time.Minute {
		test.Errorf("有効期限は約 1 時間後を期待しましたが、%v でした", claims.ExpiresAt.Time)
	}
}

// TestAuthService_Login_同じアカウントは同じユーザーID は、
// 同じ外部アカウントなら何度ログインしても同じユーザー ID になり、別アカウントなら別 ID になることを確認する。
func TestAuthService_Login_同じアカウントは同じユーザーID(test *testing.T) {
	service, _ := newTestAuthService(test)
	ctx := context.Background()

	first, _ := service.Login(ctx, "dev", "alice")
	second, _ := service.Login(ctx, "dev", "alice")
	other, _ := service.Login(ctx, "dev", "bob")

	if first.UserID != second.UserID {
		test.Errorf("同じアカウントは同じ ID を期待しましたが、%s と %s でした", first.UserID, second.UserID)
	}
	if first.UserID == other.UserID {
		test.Error("別のアカウントは別の ID を期待しましたが、同じでした")
	}
}

// TestAuthService_Login_異常系 は、不正な入力が拒否されることを確認する。
func TestAuthService_Login_異常系(test *testing.T) {
	testCases := []struct {
		name     string
		provider string
		token    string
	}{
		{name: "未対応の provider", provider: "unknown", token: "alice"},
		{name: "provider が空", provider: "", token: "alice"},
		{name: "token が空", provider: "dev", token: ""},
		{name: "token が空白だけ", provider: "dev", token: "   "},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			service, _ := newTestAuthService(test)

			_, err := service.Login(context.Background(), testCase.provider, testCase.token)

			if !errors.Is(err, model.ErrInvalidArgument) {
				test.Errorf("ErrInvalidArgument を期待しましたが、%v でした", err)
			}
		})
	}
}
