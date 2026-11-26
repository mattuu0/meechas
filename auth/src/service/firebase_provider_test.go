package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/meecha/auth/model"
)

const (
	testProjectID  = "meecha-test"
	testFirebaseID = "firebase-user-1"
	testKeyID      = "key-1"
)

// fakeCertificateSource は、決まった鍵 ID に対して決まった公開鍵を返す偽物。
type fakeCertificateSource struct {
	keyID string
	key   *rsa.PublicKey
}

func (fake *fakeCertificateSource) PublicKey(ctx context.Context, keyID string) (*rsa.PublicKey, error) {
	if keyID != fake.keyID {
		return nil, errors.New("未知の鍵 ID")
	}
	return fake.key, nil
}

// generateRSAKey は、テスト用の RSA 鍵を作る。
func generateRSAKey(test *testing.T) *rsa.PrivateKey {
	test.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		test.Fatalf("鍵の生成に失敗しました: %v", err)
	}
	return key
}

// signFirebaseToken は、Firebase の ID トークンに見立てた JWT を署名して返す。
func signFirebaseToken(test *testing.T, key *rsa.PrivateKey, keyID string, claims jwt.RegisteredClaims) string {
	test.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	if keyID != "" {
		token.Header["kid"] = keyID
	}
	tokenText, err := token.SignedString(key)
	if err != nil {
		test.Fatalf("トークンの署名に失敗しました: %v", err)
	}
	return tokenText
}

// validFirebaseClaims は、検証を通る Firebase の ID トークンのクレームを返す。
func validFirebaseClaims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Subject:   testFirebaseID,
		Issuer:    "https://securetoken.google.com/" + testProjectID,
		Audience:  jwt.ClaimStrings{testProjectID},
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}
}

// TestFirebaseProvider_Verify_正しいトークンはユーザーIDを返す は、正常系を確認する。
func TestFirebaseProvider_Verify_正しいトークンはユーザーIDを返す(test *testing.T) {
	key := generateRSAKey(test)
	provider := NewFirebaseProvider(testProjectID, &fakeCertificateSource{keyID: testKeyID, key: &key.PublicKey})

	uid, err := provider.Verify(context.Background(), signFirebaseToken(test, key, testKeyID, validFirebaseClaims()))

	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v でした", err)
	}
	if uid != testFirebaseID {
		test.Errorf("ユーザー ID %s を期待しましたが、%s でした", testFirebaseID, uid)
	}
}

// TestFirebaseProvider_Verify_無効なトークンは拒否する は、拒否すべきトークンがすべて Unauthorized になることを確認する。
func TestFirebaseProvider_Verify_無効なトークンは拒否する(test *testing.T) {
	key := generateRSAKey(test)
	otherKey := generateRSAKey(test)

	expired := validFirebaseClaims()
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))

	wrongAudience := validFirebaseClaims()
	wrongAudience.Audience = jwt.ClaimStrings{"other-project"}

	wrongIssuer := validFirebaseClaims()
	wrongIssuer.Issuer = "https://securetoken.google.com/other-project"

	noSubject := validFirebaseClaims()
	noSubject.Subject = ""

	issuedInFuture := validFirebaseClaims()
	issuedInFuture.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Hour))

	testCases := []struct {
		name  string
		token string
	}{
		{name: "でたらめな文字列", token: "abc.def.ghi"},
		{name: "空文字", token: ""},
		{name: "別の鍵で署名", token: signFirebaseToken(test, otherKey, testKeyID, validFirebaseClaims())},
		{name: "kid がない", token: signFirebaseToken(test, key, "", validFirebaseClaims())},
		{name: "未知の kid", token: signFirebaseToken(test, key, "unknown", validFirebaseClaims())},
		{name: "期限切れ", token: signFirebaseToken(test, key, testKeyID, expired)},
		{name: "aud が違う", token: signFirebaseToken(test, key, testKeyID, wrongAudience)},
		{name: "iss が違う", token: signFirebaseToken(test, key, testKeyID, wrongIssuer)},
		{name: "sub がない", token: signFirebaseToken(test, key, testKeyID, noSubject)},
		{name: "未来に発行された", token: signFirebaseToken(test, key, testKeyID, issuedInFuture)},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			provider := NewFirebaseProvider(testProjectID, &fakeCertificateSource{keyID: testKeyID, key: &key.PublicKey})

			_, err := provider.Verify(context.Background(), testCase.token)

			if !errors.Is(err, model.ErrUnauthorized) {
				test.Errorf("ErrUnauthorized を期待しましたが、%v でした", err)
			}
		})
	}
}

// makeCertificatePEM は、公開鍵を含む自己署名の証明書を PEM 形式で作る。
func makeCertificatePEM(test *testing.T, key *rsa.PrivateKey) string {
	test.Helper()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		test.Fatalf("証明書の作成に失敗しました: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// newCertificateServer は、Google の証明書配布元の代わりになるテスト用サーバーを起動する。
// requestCount には、受け取ったリクエストの回数が記録される。
func newCertificateServer(test *testing.T, certificates map[string]string, cacheControl string, requestCount *atomic.Int32) *httptest.Server {
	test.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestCount.Add(1)
		writer.Header().Set("Cache-Control", cacheControl)
		_ = json.NewEncoder(writer).Encode(certificates)
	}))
	test.Cleanup(server.Close)
	return server
}

// TestGoogleCertificateSource_証明書を取得してキャッシュする は、
// 取得した証明書から公開鍵が取れること、期限内は再取得しないこと、期限切れで再取得することを確認する。
func TestGoogleCertificateSource_証明書を取得してキャッシュする(test *testing.T) {
	key := generateRSAKey(test)
	var requestCount atomic.Int32
	server := newCertificateServer(test, map[string]string{testKeyID: makeCertificatePEM(test, key)}, "public, max-age=3600", &requestCount)

	currentTime := time.Now()
	source := &googleCertificateSource{url: server.URL, httpClient: server.Client(), now: func() time.Time { return currentTime }}
	ctx := context.Background()

	publicKey, err := source.PublicKey(ctx, testKeyID)
	if err != nil {
		test.Fatalf("エラーなしを期待しましたが、%v でした", err)
	}
	if !publicKey.Equal(&key.PublicKey) {
		test.Error("証明書の公開鍵と一致することを期待しました")
	}

	// 期限内にもう一度呼んでも、取り直さない。
	_, _ = source.PublicKey(ctx, testKeyID)
	if requestCount.Load() != 1 {
		test.Errorf("期限内は再取得しないことを期待しましたが、%d 回取得されました", requestCount.Load())
	}

	// 期限（1 時間）を過ぎたら、取り直す。
	currentTime = currentTime.Add(2 * time.Hour)
	_, _ = source.PublicKey(ctx, testKeyID)
	if requestCount.Load() != 2 {
		test.Errorf("期限切れ後は再取得することを期待しましたが、%d 回でした", requestCount.Load())
	}
}

// TestGoogleCertificateSource_未知の鍵IDはエラー は、配布元にない鍵 ID を指定するとエラーになることを確認する。
func TestGoogleCertificateSource_未知の鍵IDはエラー(test *testing.T) {
	key := generateRSAKey(test)
	var requestCount atomic.Int32
	server := newCertificateServer(test, map[string]string{testKeyID: makeCertificatePEM(test, key)}, "max-age=3600", &requestCount)
	source := &googleCertificateSource{url: server.URL, httpClient: server.Client(), now: time.Now}

	if _, err := source.PublicKey(context.Background(), "unknown"); err == nil {
		test.Error("エラーを期待しましたが、nil でした")
	}
}

// TestParseMaxAge は、Cache-Control ヘッダーから有効期間を取り出せることを確認する。
func TestParseMaxAge(test *testing.T) {
	testCases := []struct {
		cacheControl string
		want         time.Duration
	}{
		{cacheControl: "public, max-age=19400, must-revalidate, no-transform", want: 19400 * time.Second},
		{cacheControl: "max-age=60", want: 60 * time.Second},
		{cacheControl: "", want: defaultCertificateTTL},
		{cacheControl: "no-cache", want: defaultCertificateTTL},
	}

	for _, testCase := range testCases {
		if got := parseMaxAge(testCase.cacheControl); got != testCase.want {
			test.Errorf("%q は %v を期待しましたが、%v でした", testCase.cacheControl, testCase.want, got)
		}
	}
}
