package middlewares

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

const (
	testIssuer   = "meecha-auth"
	testAudience = "meecha-api"
	testUserID   = "00000000-0000-0000-0000-000000000001"
)

// generateKey は、テスト用の RSA 鍵を作る。
func generateKey(test *testing.T) *rsa.PrivateKey {
	test.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		test.Fatalf("鍵の生成に失敗しました: %v", err)
	}
	return key
}

// signToken は、指定した鍵とクレームで署名した JWT を返す。
func signToken(test *testing.T, key *rsa.PrivateKey, claims jwt.RegisteredClaims) string {
	test.Helper()
	tokenText, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
	if err != nil {
		test.Fatalf("トークンの署名に失敗しました: %v", err)
	}
	return tokenText
}

// validClaims は、検証を通るクレームを返す。
func validClaims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   testUserID,
		Issuer:    testIssuer,
		Audience:  jwt.ClaimStrings{testAudience},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
}

// requestWithToken は、JWT ミドルウェアを付けたルートに、指定したヘッダーでリクエストを送る。
// ルートは、認証済みのユーザー ID をボディに返す。
func requestWithToken(publicKey *rsa.PublicKey, authorization string) *httptest.ResponseRecorder {
	server := echo.New()
	server.HTTPErrorHandler = newErrorHandler(server)
	server.GET("/me", func(echoCtx echo.Context) error {
		return echoCtx.String(http.StatusOK, UserID(echoCtx))
	}, JWT(publicKey, testIssuer, testAudience))

	request := httptest.NewRequest(http.MethodGet, "/me", nil)
	if authorization != "" {
		request.Header.Set(echo.HeaderAuthorization, authorization)
	}
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder
}

// TestJWT_正しいトークンならユーザーIDが取れる は、正常系を確認する。
func TestJWT_正しいトークンならユーザーIDが取れる(test *testing.T) {
	key := generateKey(test)

	recorder := requestWithToken(&key.PublicKey, "Bearer "+signToken(test, key, validClaims()))

	if recorder.Code != http.StatusOK {
		test.Fatalf("200 を期待しましたが、%d でした", recorder.Code)
	}
	if recorder.Body.String() != testUserID {
		test.Errorf("ユーザー ID %s を期待しましたが、%s でした", testUserID, recorder.Body.String())
	}
}

// TestJWT_無効なトークンは401 は、拒否すべきトークンがすべて 401 になることを確認する。
func TestJWT_無効なトークンは401(test *testing.T) {
	key := generateKey(test)
	otherKey := generateKey(test)

	expiredClaims := validClaims()
	expiredClaims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))

	wrongAudienceClaims := validClaims()
	wrongAudienceClaims.Audience = jwt.ClaimStrings{"other-service"}

	wrongIssuerClaims := validClaims()
	wrongIssuerClaims.Issuer = "other-issuer"

	noSubjectClaims := validClaims()
	noSubjectClaims.Subject = ""

	noExpirationClaims := validClaims()
	noExpirationClaims.ExpiresAt = nil

	testCases := []struct {
		name          string
		authorization string
	}{
		{name: "ヘッダーなし", authorization: ""},
		{name: "Bearer がない", authorization: signToken(test, key, validClaims())},
		{name: "トークンが空", authorization: "Bearer "},
		{name: "でたらめな文字列", authorization: "Bearer abc.def.ghi"},
		{name: "別の鍵で署名", authorization: "Bearer " + signToken(test, otherKey, validClaims())},
		{name: "期限切れ", authorization: "Bearer " + signToken(test, key, expiredClaims)},
		{name: "audience が違う", authorization: "Bearer " + signToken(test, key, wrongAudienceClaims)},
		{name: "issuer が違う", authorization: "Bearer " + signToken(test, key, wrongIssuerClaims)},
		{name: "sub がない", authorization: "Bearer " + signToken(test, key, noSubjectClaims)},
		{name: "有効期限がない", authorization: "Bearer " + signToken(test, key, noExpirationClaims)},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			recorder := requestWithToken(&key.PublicKey, testCase.authorization)

			if recorder.Code != http.StatusUnauthorized {
				test.Errorf("401 を期待しましたが、%d でした", recorder.Code)
			}
		})
	}
}
