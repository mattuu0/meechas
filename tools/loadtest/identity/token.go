package identity

import (
	"crypto/rsa"
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// LoadPrivateKey は、PEM 形式の RSA 秘密鍵をファイルから読み込む。
func LoadPrivateKey(path string) (*rsa.PrivateKey, error) {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("秘密鍵を読み込めません: %w", err)
	}
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("秘密鍵 (PEM) を解析できません: %w", err)
	}
	return privateKey, nil
}

// TokenSigner は、モックユーザーのアクセストークン（JWT）を署名して作る。
//
// auth サービスと同じ形式（RS256、sub = ユーザー ID、iss、aud、exp）で署名するので、
// backend からは、本物のログインで発行されたトークンと見分けがつかない。
type TokenSigner struct {
	privateKey *rsa.PrivateKey
	issuer     string
	audience   string
	ttl        time.Duration

	// now は現在時刻を返す関数。テストで時刻を固定できるように、差し替え可能にしている。
	now func() time.Time
}

// NewTokenSigner は TokenSigner を作る。
func NewTokenSigner(privateKey *rsa.PrivateKey, issuer string, audience string, ttl time.Duration) *TokenSigner {
	return &TokenSigner{
		privateKey: privateKey,
		issuer:     issuer,
		audience:   audience,
		ttl:        ttl,
		now:        time.Now,
	}
}

// Sign は、指定したユーザーのアクセストークンと、その有効期限を返す。
func (signer *TokenSigner) Sign(userID string) (string, time.Time, error) {
	currentTime := signer.now()
	expiresAt := currentTime.Add(signer.ttl)

	claims := jwt.RegisteredClaims{
		Subject:   userID,
		Issuer:    signer.issuer,
		Audience:  jwt.ClaimStrings{signer.audience},
		IssuedAt:  jwt.NewNumericDate(currentTime),
		ExpiresAt: jwt.NewNumericDate(expiresAt),
	}
	tokenText, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(signer.privateKey)
	if err != nil {
		return "", time.Time{}, err
	}
	return tokenText, expiresAt, nil
}

// TokenSource は、ユーザーごとにアクセストークンを保持し、期限が近づいたら作り直す。
//
// 長時間の負荷テストでも、トークンの期限切れで失敗しないようにするためのもの。
// 署名は計算が重いので、毎回は行わず、有効なうちは同じトークンを使い回す。
type TokenSource struct {
	signer *TokenSigner

	mutex  sync.Mutex
	tokens map[string]cachedToken
}

type cachedToken struct {
	text      string
	expiresAt time.Time
}

// NewTokenSource は TokenSource を作る。
func NewTokenSource(signer *TokenSigner) *TokenSource {
	return &TokenSource{signer: signer, tokens: map[string]cachedToken{}}
}

// Token は、ユーザーの有効なアクセストークンを返す。
//
// 署名（RSA）は計算が重いので、ロックを持ったまま行わない。
// ロックの中で行うと、全ユーザーの署名が 1 つずつ順番になり、CPU のコアがいくつあっても、1 コアしか使えない。
// （同じユーザーのトークンを、同時に 2 回作ってしまうことがあるが、どちらも有効なので問題ない）
func (source *TokenSource) Token(userID string) (string, error) {
	// 期限まで、有効期間の 1 割（最大 1 分）を切ったら、作り直す。
	refreshMargin := min(time.Minute, source.signer.ttl/10)

	source.mutex.Lock()
	cached, found := source.tokens[userID]
	source.mutex.Unlock()
	if found && source.signer.now().Before(cached.expiresAt.Add(-refreshMargin)) {
		return cached.text, nil
	}

	tokenText, expiresAt, err := source.signer.Sign(userID)
	if err != nil {
		return "", err
	}

	source.mutex.Lock()
	source.tokens[userID] = cachedToken{text: tokenText, expiresAt: expiresAt}
	source.mutex.Unlock()
	return tokenText, nil
}

// Warm は、全ユーザーのトークンを、先に並列で作っておく。
//
// 負荷の開始時に、全ユーザーが一斉に最初のリクエストを送ると、その中で署名が必要になり、
// 開始が遅れて、レスポンス時間にも署名の時間が混ざってしまう。それを避けるために、負荷の前に済ませる。
func (source *TokenSource) Warm(userIDs []string) error {
	workers := runtime.NumCPU()
	jobs := make(chan string)
	errs := make(chan error, workers)

	var waitGroup sync.WaitGroup
	for range workers {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			for userID := range jobs {
				if _, err := source.Token(userID); err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	for _, userID := range userIDs {
		select {
		case jobs <- userID:
		case err := <-errs:
			close(jobs)
			waitGroup.Wait()
			return err
		}
	}
	close(jobs)
	waitGroup.Wait()

	select {
	case err := <-errs:
		return err
	default:
		return nil
	}
}
