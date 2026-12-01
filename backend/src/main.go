// meecha の API サーバーのエントリーポイント。
// 依存関係の組み立て（repository → service → controller）と、起動・停止だけを行う。
package main

import (
	"context"
	"crypto/rsa"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/meecha/backend/controller"
	"github.com/meecha/backend/middlewares"
	"github.com/meecha/backend/model"
	"github.com/meecha/backend/repository"
	"github.com/meecha/backend/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	// "github.com/labstack/echo-contrib/pprof"
	"net/http/pprof"
)

// shutdownTimeout は、停止の合図を受けてから、処理中のリクエストの完了を待つ最大時間。
const shutdownTimeout = 10 * time.Second

func main() {
	// 接続先などの設定は環境変数から受け取る（docker-compose.yml で設定している）。
	// TranslateError を有効にすると、一意制約違反などが gorm.ErrDuplicatedKey に変換される。
	database, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{TranslateError: true})
	if err != nil {
		log.Fatalf("PostgreSQL への接続に失敗しました: %v", err)
	}

	sqlDB, err := database.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(30)                  // 同時に開く上限
	sqlDB.SetMaxIdleConns(30)                  // 使い回すために残す数(上限と同じにする)
	sqlDB.SetConnMaxLifetime(30 * time.Minute) // 定期的に作り直す

	// テーブルを自動で作成・更新する。
	// 開発初期だけの簡易的な方法で、本格運用ではマイグレーションツールに切り替える予定。
	err = database.AutoMigrate(&model.User{}, &model.Friendship{}, &model.UserSetting{}, &model.IgnoreArea{})
	if err != nil {
		log.Fatalf("マイグレーションに失敗しました: %v", err)
	}

	redisClient := redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR"), Password: os.Getenv("REDIS_PASSWORD")})

	publicKey, err := loadPublicKey(os.Getenv("JWT_PUBLIC_KEY"), os.Getenv("JWT_PUBLIC_KEY_PATH"))
	if err != nil {
		log.Fatalf("JWT の公開鍵の読み込みに失敗しました: %v", err)
	}

	// 依存関係を内側（repository）から順に組み立てる。
	userRepository := repository.NewUserRepository(database)
	friendRepository := repository.NewFriendRepository(database, redisClient)
	settingRepository := repository.NewSettingRepository(database,redisClient)
	locationRepository := repository.NewLocationRepository(redisClient)
	healthRepository := repository.NewHealthRepository(database, redisClient)

	userService := service.NewUserService(userRepository)
	friendService := service.NewFriendService(userRepository, friendRepository)
	settingService := service.NewSettingService(settingRepository)
	locationService := service.NewLocationService(locationRepository, friendRepository, settingRepository, userRepository)
	healthService := service.NewHealthService(healthRepository)

	server := echo.New()
	g := server.Group("/debug/pprof")
	g.GET("/", echo.WrapHandler(http.HandlerFunc(pprof.Index)))
	g.GET("/cmdline", echo.WrapHandler(http.HandlerFunc(pprof.Cmdline)))
	g.GET("/profile", echo.WrapHandler(http.HandlerFunc(pprof.Profile)))
	g.GET("/symbol", echo.WrapHandler(http.HandlerFunc(pprof.Symbol)))
	g.GET("/trace", echo.WrapHandler(http.HandlerFunc(pprof.Trace)))
	g.GET("/*", echo.WrapHandler(http.HandlerFunc(pprof.Index)))       // heap, goroutine, block, mutex など
	g.POST("/symbol", echo.WrapHandler(http.HandlerFunc(pprof.Symbol)))
	server.HideBanner = true
	middlewares.Register(server)

	// 認証が不要なルート
	controller.NewHealthController(healthService).Register(server)

	// 認証が必要なルート（JWT を検証してから各 controller に渡す）
	authenticated := server.Group("", middlewares.JWT(publicKey, getEnv("JWT_ISSUER", "meecha-auth"), getEnv("JWT_AUDIENCE", "meecha-api")))
	controller.NewUserController(userService).Register(authenticated)
	controller.NewFriendController(friendService).Register(authenticated)
	controller.NewSettingController(settingService).Register(authenticated)
	controller.NewLocationController(locationService).Register(authenticated)

	runUntilSignal(server, ":"+getEnv("PORT", "8080"))
}

// runUntilSignal は、サーバーを起動し、停止の合図（SIGTERM / Ctrl+C）を受けたら安全に停止する。
//
// 台数を増減させる（スケールイン・ローリングデプロイ）とき、
// 処理中のリクエストを途中で切らないように、完了を待ってから終了する。
func runUntilSignal(server *echo.Echo, address string) {
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.Start(address); err != nil && !errors.Is(err, http.ErrServerClosed) {
			server.Logger.Fatal(err)
		}
	}()

	// 停止の合図が来るまでここで待つ。
	<-signalCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		server.Logger.Error(err)
	}
}

// loadPublicKey は、PEM 形式の RSA 公開鍵を読み込む。
// pemText (環境変数 JWT_PUBLIC_KEY) があればそれを使い、なければ path のファイルを読む。
// pemText の改行は、「\n」(バックスラッシュと n) と書いてもよい。
// launchs のように、ファイルと環境変数を別々に反映する環境でも、起動できるようにするため。
func loadPublicKey(pemText string, path string) (*rsa.PublicKey, error) {
	if pemText != "" {
		return jwt.ParseRSAPublicKeyFromPEM([]byte(strings.ReplaceAll(pemText, `\n`, "\n")))
	}
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return jwt.ParseRSAPublicKeyFromPEM(pemBytes)
}

// getEnv は環境変数を返す。未設定のときは fallback を返す。
func getEnv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
