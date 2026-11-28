# 負荷テストの手順（本番と同じ環境）

本番と同じ構成の**別の環境（ステージング）**を作って、そこに負荷をかける手順。
負荷テストの道具は [tools/loadtest](tools/loadtest/README.md)。

## 1. 考え方

**本番そのものには、負荷をかけない。** 負荷テストは、大量のユーザーとフレンド関係を作り、
本番の nginx のアクセス制限にもかかり、実際の利用者の体験を悪くするため。

代わりに、**本番と同じ構成を、本番とは別のプロジェクトで動かす**。
本番の compose（`docker-compose.prod.yml`）を**そのまま使い**、違いは `docker-compose.staging.yml` の最小限の上書きだけにしている。

| | 本番 | ステージング |
|---|---|---|
| 構成 | postgres、redis、api、auth、gateway(nginx)、cloudflared | 同じ（**cloudflared だけ**起動しない） |
| イメージ | 本番イメージ（distroless） | 同じ |
| gateway の設定 | `infra/nginx/`（アクセス数の制限あり） | 同じファイル |
| プロジェクト名 | `meechas` | `meecha-staging` |
| コンテナ・ネットワーク・DB のボリューム | `meechas-*` | `meecha-staging-*`（**完全に別**） |
| 公開 | Cloudflare Tunnel（インターネット） | `127.0.0.1:18090`（この PC の中だけ） |
| JWT の鍵 | `keys/` | `keys-staging/`（**別の鍵**） |
| パスワードなどの値 | `.env` | `.env.staging`（ダミー） |

## 2. 必ず守ること

- **`-target` に、本番を指定しない。** 本番の gateway は、この PC のポート（例: `11188`）にも公開されていることがある。
  ステージングは `http://localhost:18090`。**ポート番号を、毎回確認する。**
- **本番の鍵（`keys/`）を、負荷テストに使わない。** ステージングは `keys-staging/` の別の鍵を使う。
  そのため、間違えて本番に向けても、認証（401）で、すべて失敗する（本番にはデータが作られない）。
- 負荷テストのコマンドは、**`task staging:*`** から実行する。対象と鍵が、ステージング用に設定済み。
- 本番と開発用（`task up`）の環境は、触らない。

## 3. 準備（最初の 1 回）

必要なもの: Docker、[Task](https://taskfile.dev/installation/)、`openssl`、Go（負荷テストツールのビルドに使う）。

```bash
task staging:init
```

次の 2 つが作られる（どちらも Git 管理外）。

- `.env.staging` … ステージング用の設定（ダミーのパスワードなど）。ポートを変えるときは `STAGING_PORT`
- `keys-staging/` … ステージング専用の JWT 鍵

## 4. 起動

```bash
task staging:up        # ビルドして起動 (初回は数分かかる)
task staging:ps        # 全部 running / healthy か確認
task staging:health    # {"status":"ok"} が返ればよい
```

起動するのは、`postgres`、`redis`、`api`、`auth`、`gateway` の 5 つ。

## 5. 負荷テストを実行する

```bash
# ターミナルの画面で操作する (リアルタイムのグラフが見られる)
task staging:loadtest

# 画面なしで実行する (人数や時間は、オプションで指定)
task staging:run -- -users 200 -friends 8 -duration 5m
```

設定は [`tools/loadtest/staging.json`](tools/loadtest/staging.json) に入っている（対象、鍵、接続元 IP のヘッダー、乱数の種）。
`-users` などのオプションを足すと、そちらが優先される。主なオプションは [tools/loadtest/README.md](tools/loadtest/README.md) を参照。

### 事前準備を速くする（人数が多いとき）

人数やフレンドが多いと、API 経由の準備は、とても時間がかかる（5,000 人・フレンド平均 20 人で、約 10 万リクエスト）。
**ステージングの PostgreSQL に直接書き込む**方法を使うと、数秒で終わる。

```bash
task staging:run -- -users 5000 -friends 20 -setup db -duration 5m
```

- **接続先は、`task staging:*` が、自動で設定する。** ステージングの postgres は、ポートを公開していない（本番と同じ）ので、
  `localhost` からはつながらない。そこで、起動中の postgres の**コンテナの IP**と、`.env.staging` のユーザー名・パスワードから、
  接続できる接続先を、毎回調べて使う（Linux の Docker）。再起動も、設定の変更も、要らない
  - Docker Desktop（macOS / Windows）では、コンテナの IP に、ホストからつなげない。その場合は、
    [`docker-compose.staging.yml`](docker-compose.staging.yml) の `postgres:` の `ports:` の 2 行（コメントアウトされている）を有効にして、
    `task staging:up` を実行する（`127.0.0.1:15433` に公開される）。
    ⚠️ **`postgres` コンテナが作り直されるので、DB を tmpfs（メモリ）に置いているときは、準備済みのデータが消える。** テスト中は、実行しない
- 一度準備した状態は、**スナップショット**に保存して、次回から準備をスキップできる
  （DB を tmpfs に置いて、コンテナを作り直すたびにデータが消える環境では、特に便利）:

```bash
task staging:run -- -users 5000 -friends 20 -setup db -snapshot loadtest-snapshots/5000.sql.gz -duration 5m
```

  1 回目は準備して保存、2 回目以降は復元（準備のスキップ）。**同じ条件で、何度もテストを繰り返す**ときに便利。
  詳しくは [tools/loadtest/README.md](tools/loadtest/README.md)。
- **API 経由の準備を、200 並列などに増やすのは避ける。** サーバーの DB 接続が尽きて、止まることがある（→「うまくいかないとき」）

### 「接続元 IP のヘッダー」について（`CF-Connecting-IP`）

本番の gateway は、`CF-Connecting-IP` ヘッダーで利用者を区別して、**接続元ごと**にアクセス数を制限している
（API は 1 秒に 20 回まで、ログインは 1 秒に 2 回まで。超えると 429）。

負荷テストを 1 台から送ると、そのままでは**全員が同じ接続元に見えて、すぐ 429 になる**。
実際の利用者は別々の接続元なので、実態と合わない。
そこで、ツールは、**ユーザーごとに別の IP を、このヘッダーで名乗る**（`staging.json` で設定済み）。
これで、本番と同じ制限が、「利用者ごと」にかかる。

## 6. テストの進め方

同じ条件で比べられるように、**乱数の種（`seed`）は変えない**（`staging.json` で固定してある）。
同じ種なら、同じユーザー・フレンド関係・動きになる。

人数は、本番で想定する人数に合わせる。以下は、進め方の例。

### ① 動作確認（スモーク）

まず、ごく小さく動かして、つながること・失敗がないことを確認する。

```bash
task staging:run -- -users 10 -duration 30s
```

成功率が 100% で、ステータスが `HTTP 200` だけなら OK。

### ② 基準（ベースライン）

本番で、普段想定する人数で、5 分ほど。**以後の比較の基準**にする。

```bash
task staging:run -- -users 200 -friends 8 -duration 5m
```

### ③ 段階的に増やす

人数を増やして、どこで遅くなる・失敗するか（限界）を探す。各 5 分ほど。

```bash
task staging:run -- -users 100  -duration 5m
task staging:run -- -users 300  -duration 5m
task staging:run -- -users 600  -duration 5m
task staging:run -- -users 1000 -duration 5m
```

レポートの「目標の負荷」と「実際」の差が開いてきたら、サーバーが限界に近い。

### ④ 重い条件

フレンドが近くにいる・人が集まる、本番で最も重くなる状況を再現する。

```bash
# 近くの人同士がフレンド (近くのフレンドを探す処理が、実際に動く)
task staging:run -- -users 300 -friends 10 -layout friend-groups -friend-distance 300 -duration 5m

# 駅前などに人が集まる状況
task staging:run -- -users 300 -layout clustered -clusters 3 -cluster-radius 200 -duration 5m
```

### ⑤ 長時間（耐久）

30 分〜1 時間。**時間とともに遅くなっていないか**（Redis のメモリ、接続の枯渇、メモリリーク）を見る。

```bash
task staging:run -- -users 200 -duration 1h
```

レポートの「時間ごとの推移」で、レスポンス時間が右上がりになっていないか見る。

### ⑥ アクセス制限の確認

gateway の制限が、効いていることを確認する（本番の制限の設定が、意図どおりか）。

```bash
# 接続元 IP のヘッダーを付けない → 全員が同じ接続元に見えて、429 が返る
task staging:run -- -users 100 -duration 30s -client-ip-header ""
```

準備（ユーザーの登録など）の段階で、429 が多く返り、「事前準備の失敗が多すぎるため、中止しました」と表示されれば、制限は効いている。
（`HTTP 429` が過半数、残りが `HTTP 201`（登録できたもの）になる。すでに登録済みのユーザーは `HTTP 409`）

## 7. 実行中に見るところ

TUI のグラフのほかに、サーバー側も見る。

```bash
docker stats --no-stream $(docker ps --filter name=meecha-staging --format '{{.Names}}')   # CPU・メモリ
task staging:logs -- api                          # api のログ (エラーが出ていないか)
task staging:logs -- gateway                      # nginx のログ (429 などのステータス)
```

```bash
# Redis: 位置情報の件数、メモリ (パスワードは .env.staging の REDIS_PASSWORD)
docker exec meecha-staging-redis-1 redis-cli -a staging-redis-password --no-auth-warning info memory | grep used_memory_human
docker exec meecha-staging-redis-1 redis-cli -a staging-redis-password --no-auth-warning zcard location:geo

# PostgreSQL: 接続数
docker exec meecha-staging-postgres-1 psql -U meecha -d meecha -c "select count(*) from pg_stat_activity;"
```

## 8. 結果の見方

実行が終わると、`loadtest-results/<日時>-<実行ID>/` に、レポートができる。

| ファイル | 内容 |
|---|---|
| `report.html` | グラフつき。ブラウザで開く |
| `summary.txt` | 画面に出る内容と同じ文章 |
| `report.json` | すべての結果（あとから再表示・比較できる） |
| `timeseries.csv` | 時系列（表計算ソフトで集計する用） |

見る順番:

1. **ステータスコード別の割合** … `HTTP 200` が 100% に近いか。それ以外が出ていたら、下の表で原因を見る
2. **リクエスト数/秒 の「目標」と「実際」** … 実際が目標より低いなら、サーバーの応答が遅く、各ユーザーが前の応答を待っている（限界に近い）
3. **レスポンス時間（p95、p99）** … 平均ではなく、遅いほうの値を見る
4. **時間ごとの推移** … 右上がりなら、時間とともに遅くなっている
5. **近くのフレンドの人数** … 0 のままだと、重い処理が動いていない。`-layout friend-groups` や、範囲・通知距離を見直す

| 出ているもの | 原因の目安 |
|---|---|
| `HTTP 401` | 鍵や `issuer` / `audience` が、サーバーの設定と合っていない |
| `HTTP 429` | gateway のアクセス数の制限。接続元 IP のヘッダーが付いていない、または 1 人あたりの送信が多すぎる |
| `HTTP 500` | api の内部エラー。`task staging:logs -- api`、PostgreSQL・Redis の状態を確認 |
| `HTTP 502 / 503 / 504` | gateway から api に届いていない。api が落ちた、または過負荷 |
| 通信エラー `timeout` / `connection` | サーバーが応答しない、または接続できない。過負荷、または落ちた |

合格の基準は、サービスの要件で決める。参考（要調整）: 成功率 99.9% 以上、p95 が 300ms 以下、時間とともに遅くならない。

## 9. 結果を記録・比較する

- レポートのフォルダは、そのまま残す。**同じ種・同じ条件**で、変更の前後を比べると、変更の効果が分かる
- 実行済みのレポートを、もう一度見る: `./.bin/loadtest report loadtest-results/<フォルダ>`
- 過去のレポート（`report.json`）を `-config` に渡すと、**そのときと同じ条件**で再実行できる

```bash
./.bin/loadtest run -config loadtest-results/<フォルダ>/report.json -target http://localhost:18090 \
  -private-key keys-staging/private.pem
```

## 10. 後片付け

```bash
task staging:reset    # 停止して、DB のデータも削除 (次は、まっさらな状態から始められる)
task staging:down     # 停止だけ (データは残る)
```

テスト用のデータは、すべて**ステージングの中だけ**にある。本番には、何も作られない。
負荷テストのユーザー名は `lt_<実行ID>_<番号>`。

## 11. 本番との違い（結果を読むときの注意）

- **マシンの性能が違う。** 絶対的な数字（何人まで耐えられるか）は、本番の性能に合わせて読み替える。
  **変更の前後を、同じ環境で比べる**使い方が、いちばん確実
- **同じ PC で、負荷をかける側（ツール）と、サーバーが動く。** 大きな負荷では、お互いに CPU を奪い合う。
  大きな負荷をかけるときは、**別のマシンから**かける（ステージングを別のマシンで動かし、`-target` にそのマシンの URL を指定する）
- Cloudflare とネットワークの遅延は、含まれない（実際の利用者の体感は、これより遅い）
- **Firebase のログイン（`/auth/login`）は、負荷の対象に入らない。** ツールは、auth を通さずに、自分でトークンを署名する。
  ログインの負荷は、別に考える（本番の制限は、1 秒に 2 回）

## 12. うまくいかないとき

| 症状 | 対処 |
|---|---|
| `対象に接続できません` | `task staging:ps` で起動を確認。`task staging:up` |
| 別のサービスに転送された（301 など） | ポート `18090` を、別のものが使っている。`.env.staging` の `STAGING_PORT` を変えて、`staging.json` の `target` も合わせる |
| 事前準備の失敗が多い（401） | `-private-key` が `keys-staging/private.pem` になっているか（本番の鍵や、別の鍵だと、401 になる。それが正しい動作）。鍵を作り直したときは、`task staging:down` → `task staging:up`（api と auth が、鍵を読み直す） |
| 事前準備の失敗が多い（429） | 接続元 IP のヘッダーが付いていない（`staging.json` の `client_ip_header`）。または、`-setup-concurrency` を小さくする |
| 事前準備を、並列数を上げると止まる | backend の DB 接続が尽きている（backend に接続数の上限がなく、PostgreSQL の既定の最大接続数は 100）。`-setup-concurrency` を小さくする |
| `PostgreSQL ... に接続できません` | 表示された接続先（ホスト:ポート）を確認する。`localhost:15433` と出ているときは、ポートを公開していないか、コンテナが動いていない（`task staging:ps`）。`task staging:*` 経由で実行すれば、コンテナの IP を自動で使う |
| 事前準備を、API 経由で、並列数を上げると止まる | backend の DB 接続が尽きている（backend に接続数の上限がなく、PostgreSQL の既定の最大接続数は 100）。`-setup db`（DB に直接）を使うか、`-setup-concurrency` を小さくする |
| 起動に失敗する | `task staging:logs` で原因を確認。`.env.staging` の値が足りないときは、`.env.staging.example` と見比べる |
