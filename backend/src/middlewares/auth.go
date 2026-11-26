package middlewares

import (
	"crypto/rsa"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

// userIDContextKey は、認証済みのユーザー ID を echo のコンテキストに保存するときのキー。
const userIDContextKey = "user_id"

// JWT は、Authorization ヘッダーの Bearer トークン（JWT）を検証するミドルウェアを返す。
//
// 検証には auth サービスの公開鍵だけを使うので、auth サービスへの問い合わせは不要。
// サーバー内にセッションなどの状態を持たないため、何台に増やしても同じように動く。
// 検証に成功したら、トークンの sub（ユーザー ID）をコンテキストに保存する。
func JWT(publicKey *rsa.PublicKey, issuer string, audience string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(echoCtx echo.Context) error {
			header := echoCtx.Request().Header.Get(echo.HeaderAuthorization)
			tokenText, hasBearerPrefix := strings.CutPrefix(header, "Bearer ")
			if !hasBearerPrefix || tokenText == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "認証が必要です")
			}

			claims := &jwt.RegisteredClaims{}
			_, err := jwt.ParseWithClaims(
				tokenText,
				claims,
				func(token *jwt.Token) (any, error) { return publicKey, nil },
				jwt.WithValidMethods([]string{"RS256"}), // 署名アルゴリズムを固定して、すり替えを防ぐ
				jwt.WithIssuer(issuer),
				jwt.WithAudience(audience),
				jwt.WithExpirationRequired(),
			)
			if err != nil || claims.Subject == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "トークンが無効です")
			}

			echoCtx.Set(userIDContextKey, claims.Subject)
			return next(echoCtx)
		}
	}
}

// UserID は、JWT ミドルウェアが保存した、認証済みのユーザー ID を返す。
// JWT ミドルウェアを通っていないルートで呼ぶと、空文字を返す。
func UserID(echoCtx echo.Context) string {
	userID, _ := echoCtx.Get(userIDContextKey).(string)
	return userID
}
