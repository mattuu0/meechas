package service

import (
	"crypto/rsa"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenIssuer は、アクセストークン（JWT）を発行する。
//
// 秘密鍵で署名し、backend は対応する公開鍵だけで検証する。
// 発行側にも検証側にも状態を持たないので、台数を増やしても問題ない。
// （全台で同じ秘密鍵を使うこと）
type TokenIssuer struct {
	privateKey *rsa.PrivateKey
	issuer     string        // iss: 発行者
	audience   string        // aud: 想定する利用先
	ttl        time.Duration // 有効期間

	// now は現在時刻を返す関数。テストで時刻を固定できるように、差し替え可能にしている。
	now func() time.Time
}

// NewTokenIssuer は TokenIssuer を生成する。
func NewTokenIssuer(privateKey *rsa.PrivateKey, issuer string, audience string, ttl time.Duration) *TokenIssuer {
	return &TokenIssuer{
		privateKey: privateKey,
		issuer:     issuer,
		audience:   audience,
		ttl:        ttl,
		now:        time.Now,
	}
}

// Issue は、指定したユーザー用のアクセストークンと、その有効期限を返す。
func (issuer *TokenIssuer) Issue(userID string) (string, time.Time, error) {
	currentTime := issuer.now()
	expiresAt := currentTime.Add(issuer.ttl)

	claims := jwt.RegisteredClaims{
		Subject:   userID, // ユーザー ID
		Issuer:    issuer.issuer,
		Audience:  jwt.ClaimStrings{issuer.audience},
		IssuedAt:  jwt.NewNumericDate(currentTime),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}

	tokenText, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(issuer.privateKey)
	if err != nil {
		return "", time.Time{}, err
	}
	return tokenText, expiresAt, nil
}
