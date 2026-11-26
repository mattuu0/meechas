// Package service はビジネスロジックを担当する。
package service

import (
	"context"
	"strings"

	"github.com/meecha/auth/model"
)

// maxDevTokenLength は、開発用プロバイダーが受け付けるトークンの最大文字数。
const maxDevTokenLength = 100

// IdentityProvider は、外部の認証基盤（Firebase など）でトークンを検証する部分。
//
// 認証基盤ごとにこのインターフェースを実装して差し込む。
// 基盤を変更・追加しても、AuthService より下は変わらない。
type IdentityProvider interface {
	// Verify はトークンを検証し、その認証基盤の中でのユーザー ID を返す。
	Verify(ctx context.Context, token string) (providerUID string, err error)
}

// DevProvider は、ローカル開発用のプロバイダー。
//
// 検証は一切せず、渡された文字列をそのままユーザー ID として扱う。
// 誰でも他人になりすませるので、AUTH_DEV_MODE=true のときだけ登録し、本番では使わない。
type DevProvider struct{}

// Verify は、トークン（任意の文字列）をそのままユーザー ID として返す。
func (provider *DevProvider) Verify(ctx context.Context, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" || len(token) > maxDevTokenLength {
		return "", model.NewInvalidArgument("token は 1〜100 文字で指定してください")
	}
	return token, nil
}
