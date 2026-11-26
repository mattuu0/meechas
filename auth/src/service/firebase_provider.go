package service

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/meecha/auth/model"
)

const (
	// googleCertificatesURL は、Firebase の ID トークンの署名検証に使う公開証明書の配布先。
	googleCertificatesURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

	// defaultCertificateTTL は、配布元が有効期間を返さなかったときに使う、証明書のキャッシュ期間。
	defaultCertificateTTL = time.Hour

	// maxFirebaseUIDLength は、Firebase のユーザー ID（sub）の最大文字数。Firebase の仕様で 128 文字以内。
	maxFirebaseUIDLength = 128
)

// CertificateSource は、Firebase が ID トークンの署名に使う公開鍵を、鍵 ID（kid）から取得する。
// テストで本物の Google への通信を避けられるように、インターフェースにしている。
type CertificateSource interface {
	// PublicKey は、鍵 ID に対応する公開鍵を返す。
	PublicKey(ctx context.Context, keyID string) (*rsa.PublicKey, error)
}

// FirebaseProvider は、Firebase Authentication の ID トークンを検証するプロバイダー。
//
// Firebase Admin SDK も認証情報（サービスアカウント）も使わず、
// Google が公開している証明書だけで、署名・発行者・対象・有効期限を検証する。
// 検証の内容は Firebase 公式の「ID トークンの検証」の手順に従っている。
type FirebaseProvider struct {
	projectID    string
	certificates CertificateSource
}

// NewFirebaseProvider は FirebaseProvider を生成する。
// projectID は Firebase プロジェクトの ID（トークンの aud と、iss の末尾になる）。
func NewFirebaseProvider(projectID string, certificates CertificateSource) *FirebaseProvider {
	return &FirebaseProvider{projectID: projectID, certificates: certificates}
}

// Verify は Firebase の ID トークンを検証し、Firebase のユーザー ID（sub）を返す。
func (provider *FirebaseProvider) Verify(ctx context.Context, token string) (string, error) {
	claims := &jwt.RegisteredClaims{}

	_, err := jwt.ParseWithClaims(
		token,
		claims,
		func(parsedToken *jwt.Token) (any, error) {
			// ヘッダーの kid で、どの公開鍵で署名されたかを特定する。
			keyID, hasKeyID := parsedToken.Header["kid"].(string)
			if !hasKeyID || keyID == "" {
				return nil, errors.New("トークンに kid がありません")
			}
			return provider.certificates.PublicKey(ctx, keyID)
		},
		jwt.WithValidMethods([]string{"RS256"}), // 署名アルゴリズムを固定して、すり替えを防ぐ
		jwt.WithIssuer("https://securetoken.google.com/"+provider.projectID),
		jwt.WithAudience(provider.projectID),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(), // 未来に発行されたトークンを拒否する
	)
	if err != nil {
		return "", model.NewUnauthorized("Firebase のトークンを検証できませんでした")
	}

	if claims.Subject == "" || len(claims.Subject) > maxFirebaseUIDLength {
		return "", model.NewUnauthorized("Firebase のトークンのユーザー ID が不正です")
	}
	return claims.Subject, nil
}

// googleCertificateSource は、Google から公開証明書を取得してキャッシュする CertificateSource。
//
// 証明書は定期的に入れ替わるので、配布元が返す有効期間（Cache-Control の max-age）の間だけ保持する。
// キャッシュはサーバーごとのメモリ上にあるが、失われても取り直すだけなので、台数を増やしても問題ない。
type googleCertificateSource struct {
	url        string
	httpClient *http.Client

	// now は現在時刻を返す関数。テストで時刻を固定できるように、差し替え可能にしている。
	now func() time.Time

	mutex     sync.Mutex
	keys      map[string]*rsa.PublicKey // 鍵 ID → 公開鍵
	expiresAt time.Time                 // キャッシュの有効期限
}

// NewGoogleCertificateSource は、Google の公開証明書を使う CertificateSource を生成する。
func NewGoogleCertificateSource() CertificateSource {
	return &googleCertificateSource{
		url:        googleCertificatesURL,
		httpClient: &http.Client{Timeout: 5 * time.Second},
		now:        time.Now,
	}
}

func (source *googleCertificateSource) PublicKey(ctx context.Context, keyID string) (*rsa.PublicKey, error) {
	source.mutex.Lock()
	defer source.mutex.Unlock()

	// キャッシュが有効で、鍵 ID も見つかればそのまま返す。
	if source.now().Before(source.expiresAt) {
		if key, found := source.keys[keyID]; found {
			return key, nil
		}
	}

	// 期限切れ、または未知の鍵 ID（証明書が入れ替わった直後など）なので、取り直す。
	if err := source.refresh(ctx); err != nil {
		return nil, err
	}
	key, found := source.keys[keyID]
	if !found {
		return nil, fmt.Errorf("鍵 ID %q の公開鍵が見つかりません", keyID)
	}
	return key, nil
}

// refresh は、Google から公開証明書を取得し直してキャッシュを入れ替える。
// 呼び出し側が mutex を取得していること。
func (source *googleCertificateSource) refresh(ctx context.Context) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source.url, nil)
	if err != nil {
		return err
	}
	response, err := source.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("公開証明書の取得に失敗しました: HTTP %d", response.StatusCode)
	}

	// レスポンスは {鍵 ID: PEM 形式の証明書} の JSON。
	var pemByKeyID map[string]string
	if err := json.NewDecoder(response.Body).Decode(&pemByKeyID); err != nil {
		return err
	}

	keys := make(map[string]*rsa.PublicKey, len(pemByKeyID))
	for keyID, certificatePEM := range pemByKeyID {
		key, err := parseRSAPublicKeyFromCertificate(certificatePEM)
		if err != nil {
			return fmt.Errorf("鍵 ID %q の証明書を読み取れません: %w", keyID, err)
		}
		keys[keyID] = key
	}

	source.keys = keys
	source.expiresAt = source.now().Add(parseMaxAge(response.Header.Get("Cache-Control")))
	return nil
}

// parseRSAPublicKeyFromCertificate は、PEM 形式の X.509 証明書から RSA 公開鍵を取り出す。
func parseRSAPublicKeyFromCertificate(certificatePEM string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(certificatePEM))
	if block == nil {
		return nil, errors.New("PEM として読み取れません")
	}
	certificate, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, isRSA := certificate.PublicKey.(*rsa.PublicKey)
	if !isRSA {
		return nil, errors.New("RSA の公開鍵ではありません")
	}
	return key, nil
}

// maxAgePattern は、Cache-Control ヘッダーから max-age（秒）を取り出す正規表現。
var maxAgePattern = regexp.MustCompile(`max-age=(\d+)`)

// parseMaxAge は、Cache-Control ヘッダーからキャッシュの有効期間を取り出す。
// 取り出せなければ defaultCertificateTTL を返す。
func parseMaxAge(cacheControl string) time.Duration {
	match := maxAgePattern.FindStringSubmatch(cacheControl)
	if match == nil {
		return defaultCertificateTTL
	}
	seconds, err := strconv.Atoi(match[1])
	if err != nil {
		return defaultCertificateTTL
	}
	return time.Duration(seconds) * time.Second
}
