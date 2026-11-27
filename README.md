# meecha

位置情報共有アプリ meecha。
フレンド同士が近くにいるときに、お互いの位置を知ることができる。

- **アプリ**: Flutter（Android / iOS）→ [frontend/README.md](frontend/README.md)
- **サーバー**: Go（api と auth）、PostgreSQL、Redis → このファイル
- **API 仕様**: [docs/openapi.yaml](docs/openapi.yaml)

主な機能: ユーザー登録・変更、フレンド（検索・申請・承認・削除）、通知距離とプライベート範囲の設定、位置情報の更新と近くのフレンドの取得。

## 構成

| サービス | 役割 | 開発用のポート |
|---|---|---|
| `api` (backend) | ユーザー・フレンド・設定・位置情報の API | 8080 |
| `auth` | ログインとアクセストークン(JWT)の発行 | 8081 |
| `postgres` | ユーザー、フレンド、設定のデータ (`meecha` / `meecha_auth` の 2 DB) | 5432 |
| `redis` | 最新の位置情報(近くのユーザー検索に使う) | 6379 |

本番では、このほかに `gateway`（nginx）と `cloudflared`（Cloudflare Tunnel）が加わり、ポートはどこにも公開しない（→「公開」）。

- 言語・ライブラリ: Go、Echo、GORM
- `api` と `auth` は別の Go モジュールで、コードは共有しない
- どちらもステートレス。状態は PostgreSQL と Redis にだけ持つので、台数を増やせる
- `auth` が秘密鍵で JWT を署名し、`api` は公開鍵で検証するだけ

```
meecha/
├── docker-compose.yml        # 開発用 (プロジェクト名 meecha-dev)
├── docker-compose.prod.yml   # 本番用 (プロジェクト名 meechas)
├── docker-compose.staging.yml # ステージング用の上書き (本番と同じ構成で、負荷テスト用。→ test.md)
├── test.md                   # 負荷テストの手順 (本番と同じ環境)
├── Taskfile.yml
├── .env.example
├── backend/                  # api
│   ├── Dockerfile            # マルチステージ (dev / build / prod=distroless)
│   └── src/                  # Go モジュールのルート
│       ├── model/ repository/ service/ controller/ middlewares/
│       └── main.go
├── auth/                     # auth (backend と同じ層構成)
├── frontend/                 # モバイルアプリ (Flutter)
├── docs/openapi.yaml         # API 仕様
├── infra/
│   ├── postgres/init/        # PostgreSQL の初期化 SQL
│   └── nginx/                # 本番の gateway (パスの振り分け、アクセス数の制限)
├── tools/
│   ├── loadtest/             # 負荷テストツール (TUI)
│   └── debug/                # デバッグ画面 (ブラウザ)
├── keys/                     # JWT の鍵 (task keys で生成、Git 管理外)
└── meecha_frontend-main/     # 旧 iOS アプリ (SwiftUI)。Flutter への移植元
```

## セットアップ（開発）

### 必要なもの

- [Docker](https://docs.docker.com/get-docker/) (Docker Compose 付き)
- [Task](https://taskfile.dev/installation/)
- `openssl` (JWT の鍵生成に使う)

ホストに Go は不要。`task tidy` は Docker 経由で実行される。
`task test`、`task fmt`、`task loadtest` だけは、ホストの Go を使う。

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

> **ポートが使われているとき**: 8080 などを別のサービスが使っていると、`task health` が失敗したり、別のサービスに接続してしまう。
> `.env` の `API_PORT` / `AUTH_PORT` / `POSTGRES_PORT` / `REDIS_PORT` を変える。

### 2 回目以降

```bash
task up      # 起動
task down    # 停止
```

ソースコードを保存すると、コンテナ内の air が自動で再ビルドする。

開発用（プロジェクト名 `meecha-dev`）と、本番用（`meechas`）は、別のプロジェクトなので、
開発用の `task up` / `task down` / `task reset` は、本番のコンテナや DB には影響しない。

## 動作確認

開発用の `dev` プロバイダーで、任意の名前でログインできる。
`.env` に `AUTH_DEV_MODE=true` を書いて、`task up` で反映しておく（初期値は `false`）。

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
ブラウザで試したいときは、デバッグ画面（→「開発用のツール」）が便利。

## よく使うコマンド

`task` だけを実行すると、一覧が表示される。

| コマンド | 内容 |
|---|---|
| `task up` / `task down` | 開発用を起動 / 停止 |
| `task reset` | 開発用を停止して、DB のデータも削除（本番には影響しない） |
| `task logs -- api` | ログを表示 (`api` / `auth` / `postgres` / `redis`) |
| `task restart -- api` | 特定のコンテナを再起動 |
| `task ps` | コンテナの状態 |
| `task health` | api と auth のヘルスチェック |
| `task psql` / `task redis-cli` | PostgreSQL / Redis に接続 |
| `task keys` | JWT の鍵ペアを作る（すでにあれば何もしない） |
| `task test` | テストを実行 (backend + auth) |
| `task fmt` | フォーマット |
| `task tidy` | `go mod tidy` を実行 |
| `task build` | 本番用 (distroless) イメージをビルド |
| `task loadtest` | 負荷テストツール（TUI）を起動（→「開発用のツール」） |
| `task debug-ui` | デバッグ画面を起動（→「開発用のツール」） |
| `task prod:*` | 本番の操作（→「公開」） |
| `task staging:*` | 本番と同じ構成の、負荷テスト用の環境（→ [test.md](test.md)） |

## 環境変数

ポートや DB の設定は `.env`（雛形は `.env.example`）、サービスの設定は `docker-compose.yml` で行う。

| 変数 | 対象 | 内容 |
|---|---|---|
| `DATABASE_URL` | api / auth | PostgreSQL の接続先 |
| `REDIS_ADDR` / `REDIS_PASSWORD` | api | Redis の接続先 / パスワード（本番は必須） |
| `JWT_PUBLIC_KEY_PATH` | api | 検証用の公開鍵のパス |
| `JWT_PRIVATE_KEY_PATH` | auth | 署名用の秘密鍵のパス |
| `JWT_ISSUER` / `JWT_AUDIENCE` | api / auth | トークンの `iss` / `aud`。両方で同じ値にする |
| `ACCESS_TOKEN_TTL_MINUTES` | auth | アクセストークンの有効期間(分)。初期値は 60 |
| `FIREBASE_PROJECT_ID` | auth | Firebase のプロジェクト ID。設定すると `firebase` プロバイダー（Firebase の ID トークンでのログイン）が有効になる。本番は必須 |
| `AUTH_DEV_MODE` | auth | `true` のとき、開発用の `dev` プロバイダーを有効にする（**開発だけ**） |
| `APP_ENV` | auth | `production` のとき、`AUTH_DEV_MODE` が有効なら、起動を拒否する（本番用の構成で設定済み） |
| `CORS_ALLOW_ORIGINS` | api / auth | ブラウザから呼ぶときだけ設定（デバッグ画面用）。**本番では空にする** |
| `CLOUDFLARE_TUNNEL_TOKEN` | cloudflared | Cloudflare Tunnel のトークン（本番） |
| `APP_UID` / `APP_GID` | auth | 本番で、`keys/private.pem` の所有者の UID / GID（`id -u` / `id -g`）に合わせる |

## 公開（https://meecha.mattuu.com）

Cloudflare Tunnel 経由で公開する。サーバーのポートはどこにも公開せず、ルーターの設定も不要。
本番用の構成は `docker-compose.prod.yml`（開発用の `docker-compose.yml` とは別）。

```
アプリ ─https→ Cloudflare ─Tunnel→ cloudflared ─→ gateway (nginx) ─┬ /auth/* → auth
                                                                   └ それ以外 → api
```

### 初回の準備

1. Cloudflare Zero Trust で Tunnel を作り、トークンを `.env` の `CLOUDFLARE_TUNNEL_TOKEN` に書く
2. Tunnel の Public Hostname を、`meecha.mattuu.com` → `http://gateway:80` にする
3. `.env` に `FIREBASE_PROJECT_ID` と `REDIS_PASSWORD` を設定する（必須）。`POSTGRES_PASSWORD` も、初期値ではなく長いランダムな値にする（`openssl rand -hex 24`）。
   **`AUTH_DEV_MODE` と `CORS_ALLOW_ORIGINS` は書かない**
4. `task keys` で鍵を作る（すでに本番で使っている鍵があれば、それを `keys/` に置く）
5. `task prod:up` で起動する

### 本番の操作コマンド

| コマンド | 内容 |
|---|---|
| `task prod:up` | ビルドして起動する。すでに動いているときは、変更があるものだけ作り直す（更新のときも、これ） |
| `task prod:down` | 停止する。DB のデータ（ボリューム）は残る |
| `task prod:ps` | コンテナの状態 |
| `task prod:logs -- api` | ログを表示する（`api` / `auth` / `gateway` / `cloudflared` / `postgres` / `redis`。省略すると全部） |
| `task prod:restart -- api` | 特定のコンテナを再起動する |
| `task prod:health` | api と auth のヘルスチェック（ポートは公開していないので、gateway のコンテナの中から確認する） |

`task prod:up` の前に、`.env`（本番用の値）と `keys/` が必要。足りないときは、メッセージで案内される。
直接実行する場合は、`docker compose -f docker-compose.prod.yml <コマンド>` と同じ。

### セキュリティ上の注意

- 開発用ログイン（`AUTH_DEV_MODE`）は、誰でも他人になりすませる。公開サーバーでは使わない。
  本番用の構成では `APP_ENV=production` を設定していて、有効なままだと auth が起動を拒否する
- nginx でアクセス数を制限している（ログイン: 1 秒に 2 回、それ以外: 1 秒に 20 回まで。超えると 429）
- すでに作ったデータベースのパスワードは `.env` を変えても変わらない。
  データを消してよければ、`docker compose -f docker-compose.prod.yml down -v` で作り直し（**本番のデータがすべて消える**）、
  残すなら `ALTER USER` で変更する
- 本番用の構成は、postgres と redis のポートを公開しない。開発用の `docker-compose.yml` は公開するので、公開サーバーでは使わない

## 開発用のツール

### 負荷テストツール（`tools/loadtest`）

モックユーザーとランダムなフレンド関係を自動で作り、動きながら位置情報を送り続けて、
ステータスコード別の割合やレスポンス時間を、レポート（HTML / JSON / CSV）に残す。
ターミナルの画面（TUI）で、設定・実行・リアルタイムのグラフ・結果の確認ができる。
設定は JSON で保存・読み込みできる（乱数の種も保存されるので、同じ条件を再現できる）。

```bash
task loadtest                                   # TUI で操作する
task loadtest -- run -users 100 -duration 2m    # 画面なしで実行する
```

詳しくは [tools/loadtest/README.md](tools/loadtest/README.md)。

> ⚠️ **本番には向けない。** 大量のユーザーとフレンド関係が、DB に作られる。ローカルや検証用の環境（`-target`）に向けること。

**本番と同じ構成で試したいときは、ステージング**（本番の compose を、別のプロジェクト・別の鍵で動かす）を使う。
手順は [test.md](test.md)。

```bash
task staging:init && task staging:up     # 初回の準備と起動
task staging:loadtest                    # 負荷テスト (TUI)
task staging:reset                       # 片付け (DB のデータも削除)
```

### デバッグ画面（`tools/debug`）

ブラウザだけで、任意のユーザーとしてフレンド操作と位置情報の偽装ができる。
アプリがなくても、複数ユーザーの接近通知などを試せる。

```bash
task debug-ui    # http://localhost:8000 を開く
```

`.env` に `CORS_ALLOW_ORIGINS=*` と `AUTH_DEV_MODE=true` が必要。詳しくは [tools/debug/README.md](tools/debug/README.md)。

## 注意点

- **`AUTH_DEV_MODE` は本番では必ず無効にする。** `dev` プロバイダーは認証なしで、誰でも他人になりすませる。
- **DB を作り直したいときは `task reset`（開発用）。** `meecha_auth` は、DB ボリュームが空の初回起動時にだけ作られる。
- **`keys/` は Git に入れない。** 秘密鍵を含む。本番では全台で同じ秘密鍵を使い、Secret として渡す。
- **Firebase のログインは、`FIREBASE_PROJECT_ID` を設定すると有効になる。** ID トークンの署名・発行者・対象・有効期限を、Google の公開証明書で検証する（`auth/src/service/firebase_provider.go`）。アプリ側の設定は [frontend/README.md](frontend/README.md) を参照。
- **リフレッシュトークンは未実装。** アクセストークンの期限が切れたら、再ログインが必要。
- **本番用イメージ(distroless)はシェルがない。** 調査したいときは、`dev` ステージ(`task up` のコンテナ)を使う。
- テーブルは起動時の `AutoMigrate` で作る簡易的な方法。本格運用ではマイグレーションツールに切り替える。
- Mac からコピーしたときに混ざる `._` で始まるファイル（AppleDouble）は、`.gitignore` で除外している。

## 開発方針

- 層は `model` / `repository` / `service` / `controller` / `middlewares` に分ける。
- コメントは日本語で、理由まで書く。
- 1 文字の変数名は使わない(`*testing.T` も `test` と書く)。
- repository は interface にして、service のテストでは fake に差し替える。
- 機能を足したらテストも書く（負荷テストツール `tools/loadtest` は、テストを書かず、シンプルに保つ）。
