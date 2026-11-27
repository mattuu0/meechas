# meecha

位置情報共有アプリ meecha のバックエンド。
フレンド同士が近くにいるときに、お互いの位置を知ることができる。

## 構成

| サービス | 役割 | ポート |
|---|---|---|
| `backend` (api) | フレンド・設定・位置情報の API | 8080 |
| `auth` | ログインとアクセストークン(JWT)の発行 | 8081 |
| `postgres` | ユーザー、フレンド、設定のデータ (`meecha` / `meecha_auth` の 2 DB) | 5432 |
| `redis` | 最新の位置情報(近くのユーザー検索に使う) | 6379 |

- 言語・ライブラリ: Go、Echo、GORM
- `backend` と `auth` は別の Go モジュールで、コードは共有しない
- どちらもステートレス。状態は PostgreSQL と Redis にだけ持つので、台数を増やせる
- `auth` が秘密鍵で JWT を署名し、`backend` は公開鍵で検証するだけ

```
meecha/
├── docker-compose.yml
├── Taskfile.yml
├── .env.example
├── docs/openapi.yaml        # API 仕様
├── infra/postgres/init/     # PostgreSQL の初期化 SQL
├── keys/                    # JWT の鍵 (task keys で生成、Git 管理外)
├── frontend/                # モバイルアプリ (Flutter) → frontend/README.md
├── meecha_frontend-main/    # 旧 iOS アプリ (SwiftUI)。Flutter への移植元
├── backend/
│   ├── Dockerfile           # マルチステージ (dev / build / prod=distroless)
│   └── src/                 # Go モジュールのルート
│       ├── model/ repository/ service/ controller/ middlewares/
│       └── main.go
└── auth/
    ├── Dockerfile
    └── src/                 # backend と同じ層構成
```

## 公開（https://meecha.mattuu.com）

Cloudflare Tunnel 経由で公開する。サーバーのポートはどこにも公開せず、ルーターの設定も不要。
本番用の構成は `docker-compose.prod.yml`（開発用の `docker-compose.yml` とは別）。

```
アプリ ─https→ Cloudflare ─Tunnel→ cloudflared ─→ gateway (nginx) ─┬ /auth/* → auth
                                                                   └ それ以外 → api
```

1. Cloudflare Zero Trust で Tunnel を作り、トークンを `.env` の `CLOUDFLARE_TUNNEL_TOKEN` に書く
2. Tunnel の Public Hostname を、`meecha.mattuu.com` → `http://gateway:80` にする
3. `.env` に `FIREBASE_PROJECT_ID` を設定する（必須）。**`AUTH_DEV_MODE` と `CORS_ALLOW_ORIGINS` は書かない**
4. `task keys` で鍵を作り、`docker compose -f docker-compose.prod.yml up -d --build` で起動する

セキュリティ上の注意:

- 開発用ログイン（`AUTH_DEV_MODE`）は、誰でも他人になりすませる。公開サーバーでは使わない。
  本番用の構成では `APP_ENV=production` を設定していて、有効なままだと auth が起動を拒否する
- nginx でアクセス数を制限している（ログイン: 1 秒に 2 回、それ以外: 1 秒に 20 回まで）
- `POSTGRES_PASSWORD` と `REDIS_PASSWORD` は、長いランダムな値にする（`openssl rand -hex 24`）。
  すでに作ったデータベースのパスワードは `.env` を変えても変わらないので、データを消してよければ
  `docker compose down -v` で作り直し、残すなら `ALTER USER` で変更する
- 本番用の構成は、postgres と redis のポートを公開しない。開発用の `docker-compose.yml` は公開するので、公開サーバーでは使わない

## セットアップ

### 必要なもの

- [Docker](https://docs.docker.com/get-docker/) (Docker Compose 付き)
- [Task](https://taskfile.dev/installation/)
- `openssl` (JWT の鍵生成に使う)

ホストに Go は不要。`task tidy` は Docker 経由で実行される。
`task test` と `task fmt` だけは、ホストの Go を使う。

### 初回起動

```bash
task init
```

次の処理がまとめて実行される。

1. `.env` を `.env.example` からコピーする
2. `go mod tidy` で依存関係を解決する
3. JWT の鍵ペアを `keys/` に生成する
4. コンテナをビルドして起動する

起動したら、疎通を確認する。

```bash
task health
```

`{"status":"ok"}` が 2 回表示されればよい。

### 2 回目以降

```bash
task up      # 起動
task down    # 停止
```

ソースコードを保存すると、コンテナ内の air が自動で再ビルドする。

## 動作確認

開発用の `dev` プロバイダーで、任意の名前でログインできる。

```bash
# 1. ログインしてアクセストークンを取得
TOKEN=$(curl -s -X POST localhost:8081/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"provider":"dev","token":"alice"}' | jq -r .access_token)

# 2. プロフィールを登録 (初回のみ)
curl -s -X POST localhost:8080/user/me \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"username":"alice"}'

# 3. 位置情報を更新して、近くのフレンドを取得
curl -s -X POST localhost:8080/location/post \
  -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"latitude":35.681236,"longitude":139.767125}'
```

フレンド機能を試すには、別の名前(`bob` など)でも同じ手順でログインし、
`/friend/send` → `/friend/accept` を実行する。

全エンドポイントは [docs/openapi.yaml](docs/openapi.yaml) を参照。
[Swagger Editor](https://editor.swagger.io/) などに貼り付けると見られる。

## よく使うコマンド

`task` だけを実行すると、一覧が表示される。

| コマンド | 内容 |
|---|---|
| `task up` / `task down` | 起動 / 停止 |
| `task logs -- api` | ログを表示 (`api` / `auth` / `postgres` / `redis`) |
| `task restart -- api` | 特定のコンテナを再起動 |
| `task ps` | コンテナの状態 |
| `task psql` | PostgreSQL に接続 |
| `task redis-cli` | Redis に接続 |
| `task test` | テストを実行 (backend + auth) |
| `task fmt` | フォーマット |
| `task tidy` | `go mod tidy` を実行 |
| `task build` | 本番用 (distroless) イメージをビルド |
| `task reset` | 停止して DB のデータも削除 |

## 環境変数

`.env` (ポートと DB の設定) と、`docker-compose.yml` に書かれた環境変数で設定する。

| 変数 | サービス | 内容 |
|---|---|---|
| `DATABASE_URL` | 両方 | PostgreSQL の接続先 |
| `REDIS_ADDR` | backend | Redis の接続先 |
| `JWT_PUBLIC_KEY_PATH` | backend | 検証用の公開鍵のパス |
| `JWT_PRIVATE_KEY_PATH` | auth | 署名用の秘密鍵のパス |
| `JWT_ISSUER` / `JWT_AUDIENCE` | 両方 | トークンの `iss` / `aud`。両サービスで同じ値にする |
| `ACCESS_TOKEN_TTL_MINUTES` | auth | アクセストークンの有効期間(分)。初期値は 60 |
| `AUTH_DEV_MODE` | auth | `true` のとき、開発用の `dev` プロバイダーを有効にする |
| `FIREBASE_PROJECT_ID` | auth | Firebase のプロジェクト ID。設定すると `firebase` プロバイダー（Firebase の ID トークンでのログイン）が有効になる |

## 注意点

- **`AUTH_DEV_MODE` は本番では必ず無効にする。** `dev` プロバイダーは認証なしで、誰でも他人になりすませる。
- **DB を作り直したいときは `task reset`。** `meecha_auth` は、DB ボリュームが空の初回起動時にだけ作られる。
- **`keys/` は Git に入れない。** 秘密鍵を含む。本番では全台で同じ秘密鍵を使い、Secret として渡す。
- **Firebase のログインは、`FIREBASE_PROJECT_ID` を設定すると有効になる。** ID トークンの署名・発行者・対象・有効期限を、Google の公開証明書で検証する（`auth/src/service/firebase_provider.go`）。アプリ側の設定は [frontend/README.md](frontend/README.md) を参照。
- **リフレッシュトークンは未実装。** アクセストークンの期限が切れたら、再ログインが必要。
- **本番用イメージ(distroless)はシェルがない。** 調査したいときは、`dev` ステージ(`task up` のコンテナ)を使う。
- テーブルは起動時の `AutoMigrate` で作る簡易的な方法。本格運用ではマイグレーションツールに切り替える。

## 開発方針

- 層は `model` / `repository` / `service` / `controller` / `middlewares` に分ける。
- コメントは日本語で、理由まで書く。
- 1 文字の変数名は使わない(`*testing.T` も `test` と書く)。
- repository は interface にして、service のテストでは fake に差し替える。
- 機能を足したらテストも書く。
