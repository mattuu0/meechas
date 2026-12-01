// meecha の認証サービスのエントリーポイント。
// backend とは独立したモジュールとして開発する（コードの共有はしない）。
package main

import (
	"context"
	"crypto/rsa"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/meecha/auth/controller"
	"github.com/meecha/auth/middlewares"
	"github.com/meecha/auth/model"
	"github.com/meecha/auth/repository"
	"github.com/meecha/auth/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// shutdownTimeout は、停止の合図を受けてから、処理中のリクエストの完了を待つ最大時間。
const shutdownTimeout = 10 * time.Second

func main() {
	// TranslateError を有効にすると、一意制約違反などが gorm.ErrDuplicatedKey に変換される。
	database, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("PostgreSQL への接続に失敗しました: %v", err)
	}
	if err := database.AutoMigrate(&model.Identity{}); err != nil {
		log.Fatalf("マイグレーションに失敗しました: %v", err)
	}

	privateKey, err := loadPrivateKey(os.Getenv("JWT_PRIVATE_KEY"), os.Getenv("JWT_PRIVATE_KEY_PATH"))
	if err != nil {
		log.Fatalf("JWT の秘密鍵の読み込みに失敗しました: %v", err)
	}

	// 使える認証基盤を登録する。
	providers := map[string]service.IdentityProvider{}

	// FIREBASE_PROJECT_ID が設定されていれば、Firebase の ID トークンでログインできるようにする。
	if firebaseProjectID := os.Getenv("FIREBASE_PROJECT_ID"); firebaseProjectID != "" {
		providers["firebase"] = service.NewFirebaseProvider(firebaseProjectID, service.NewGoogleCertificateSource())
	}

	// 開発用プロバイダー。
	if os.Getenv("AUTH_DEV_MODE") == "true" {
		if os.Getenv("APP_ENV") == "production" {
			log.Fatal("APP_ENV=production では AUTH_DEV_MODE を有効にできません（誰でも他人になりすませるため）")
		}
		log.Println("警告: AUTH_DEV_MODE が有効です。誰でも他人になりすませるので、本番では使わないでください")
		providers["dev"] = &service.DevProvider{}
	}

	ttlMinutes, err := strconv.Atoi(getEnv("ACCESS_TOKEN_TTL_MINUTES", "60"))
	if err != nil {
		log.Fatalf("ACCESS_TOKEN_TTL_MINUTES が数値ではありません: %v", err)
	}
	tokenIssuer := service.NewTokenIssuer(
		privateKey,
		getEnv("JWT_ISSUER", "meecha-auth"),
		getEnv("JWT_AUDIENCE", "meecha-api"),
		time.Duration(ttlMinutes)*time.Minute,
	)

	// 依存関係を内側（repository）から順に組み立てる。
	identityRepository := repository.NewIdentityRepository(database)
	healthRepository := repository.NewHealthRepository(database)

	authService := service.NewAuthService(providers, identityRepository, tokenIssuer)
	healthService := service.NewHealthService(healthRepository)

	server := echo.New()
	server.HideBanner = true
	middlewares.Register(server)
	controller.NewHealthController(healthService).Register(server)
	controller.NewAuthController(authService).Register(server)

	runUntilSignal(server, ":"+getEnv("PORT", "8081"))
}

// runUntilSignal は、サーバーを起動し、停止の合図（SIGTERM / Ctrl+C）を受けたら安全に停止する。
// 処理中のリクエストを途中で切らないように、完了を待ってから終了する。
func runUntilSignal(server *echo.Echo, address string) {
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.Start(address); err != nil && !errors.Is(err, http.ErrServerClosed) {
			server.Logger.Fatal(err)
		}
	}()

	<-signalCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		server.Logger.Error(err)
	}
}

// loadPrivateKey は、PEM 形式の RSA 秘密鍵を読み込む。
// pemText (環境変数 JWT_PRIVATE_KEY) があればそれを使い、なければ path のファイルを読む。
// pemText の改行は、「\n」(バックスラッシュと n) と書いてもよい。
// launchs のように、ファイルと環境変数を別々に反映する環境でも、起動できるようにするため。
func loadPrivateKey(pemText string, path string) (*rsa.PrivateKey, error) {
	if pemText != "" {
		return jwt.ParseRSAPrivateKeyFromPEM([]byte(strings.ReplaceAll(pemText, `\n`, "\n")))
	}
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwt.ParseRSAPrivateKeyFromPEM(pemBytes)
}

// getEnv は環境変数を返す。未設定のときは fallback を返す。
func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
