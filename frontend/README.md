# meecha フロントエンド（Flutter）

位置情報共有アプリ meecha のモバイルアプリ（Android / iOS）。
旧 iOS アプリ（SwiftUI、`meecha_frontend-main/`）を Flutter に移植したもの。

## 画面

| 画面 | 内容 |
|---|---|
| ログイン | メールアドレス＋パスワード、Google ログイン、新規登録、パスワード再設定 |
| ユーザー名の登録 | 初回ログイン後に、フレンドが探すときに使うユーザー名を決める |
| マップ | 自分の現在地と、近くにいるフレンドを地図に表示 |
| フレンド | 「フレンド」「承認前」「申請中」の 3 タブ、ユーザー検索、申請・承認・拒否・取り消し・削除 |
| 設定 | 通知する距離、プライベート範囲（地図にピンを置く）、通知のオン・オフ、ログアウト |

アプリを開いている間は、3 秒ごとに現在地を backend へ送り、フレンドが新しく近くに来たらローカル通知を出す。
位置情報はバックグラウンドでも取得し続ける（「常に許可」が必要）。

## 構成

backend と同じ考え方で、層に分けている。

```
frontend/lib/
├── main.dart                 # 依存関係の組み立てと起動
├── app.dart                  # MaterialApp と、ログイン状態に応じた画面の切り替え
├── config/                   # 通信先、色、フォント
├── model/                    # JSON に対応するデータ（AppUser, Friend, NearbyFriend など）
├── repository/               # backend / auth の API 呼び出し（ApiClient ほか）
├── service/                  # 認証基盤、トークン管理、位置情報の監視、通知
├── controller/               # 画面の状態管理（ChangeNotifier）
├── views/                    # 画面
└── components/               # 画面で使う部品
```

- 状態管理は [provider](https://pub.dev/packages/provider)（ChangeNotifier）
- 認証基盤（Firebase など）は `AuthGateway` の裏に隠していて、差し替えられる
- アクセストークンは `TokenManager` が保持し、期限が切れたら認証基盤のトークンで自動で取り直す
- 地図は [flutter_map](https://pub.dev/packages/flutter_map)（OpenStreetMap。API キー不要）

## セットアップ

### 必要なもの

- Flutter 3.50 以上（Dart 3.14）
- Android Studio（Android SDK）または Xcode（iOS）

```bash
cd frontend
flutter pub get
```

### backend を起動する

リポジトリのルートで `task init`（詳しくはルートの [README](../README.md)）。

### ローカルの backend で動かす（開発モード・Firebase なし）

Firebase を設定しなくても、auth の開発用 `dev` プロバイダーで試せる。

```bash
flutter run --dart-define=AUTH_MODE=dev
```

- ログイン画面で入力した **メールアドレス（パスワードは何でもよい）** が、そのままユーザーの識別子になる
- 「Google」のボタンは、固定の開発用ユーザーでログインする
- auth 側が `AUTH_DEV_MODE=true`（docker-compose の初期設定）のときだけ動く。本番では使わない

### 通信先を変える

| 変数 | 初期値 | 内容 |
|---|---|---|
| `API_BASE_URL` | `http://localhost:8080`（Android エミュレーターは `http://10.0.2.2:8080`） | backend の URL |
| `AUTH_BASE_URL` | `http://localhost:8081`（Android エミュレーターは `http://10.0.2.2:8081`） | auth の URL |
| `AUTH_MODE` | `firebase` | `dev` にすると開発モード |

実機で試すときは、開発マシンの IP アドレスを指定する。

```bash
flutter run --dart-define=AUTH_MODE=dev \
  --dart-define=API_BASE_URL=http://192.168.0.10:8080 \
  --dart-define=AUTH_BASE_URL=http://192.168.0.10:8081
```

### Firebase でログインする

1. [Firebase コンソール](https://console.firebase.google.com/)でプロジェクトを作り、Authentication で「メール / パスワード」と「Google」を有効にする
2. Firebase の設定を、アプリに組み込む（どちらか）
   - `flutterfire configure` を使う（推奨）
     ```bash
     dart pub global activate flutterfire_cli
     flutterfire configure --project=<Firebase のプロジェクト ID>
     ```
   - 手動で行う場合は、Android は `android/app/google-services.json` と Gradle の `com.google.gms.google-services` プラグイン、iOS は `GoogleService-Info.plist` と、その `REVERSED_CLIENT_ID` の URL スキームを追加する
3. Android で Google ログインを使うには、Firebase に **SHA-1 フィンガープリント**の登録が必要
4. auth に Firebase のプロジェクト ID を渡す。リポジトリのルートの `.env` に設定して `task up`
   ```
   FIREBASE_PROJECT_ID=<Firebase のプロジェクト ID>
   ```
5. 開発モードを付けずに起動する
   ```bash
   flutter run
   ```

ログインの流れ: アプリが Firebase の ID トークンを取得 → auth の `/auth/login` に渡す → meecha のアクセストークン（JWT）を受け取る → backend の API に付けて呼ぶ。

> 注意: Firebase のログイン（メール・Google）は、この環境では実際の Firebase プロジェクトがないため、
> 動作確認できていない。auth 側の ID トークン検証と、アプリ側の処理は、それぞれテストで確認している。

## テスト

```bash
flutter analyze
flutter test
```

- モデル、API 通信、トークン管理、位置情報の監視、各 controller、各画面（地図上のピンの追加・ドラッグ・削除を含む）をテストしている
- 通信・位置情報・通知・認証基盤は、偽物（`test/fakes.dart`）に差し替えている

## 旧アプリ（SwiftUI）からの主な変更点

移植にあたって、画面の見た目と動作は旧アプリに合わせた。次の点だけ異なる。

| 変更 | 理由 |
|---|---|
| 通信先を、新しい backend / auth の API に変更 | 旧アプリは別のサーバーの API を呼んでいた。申請の操作は、リクエスト ID ではなく user_id で行う |
| ログインを Firebase（メール・Google）に変更 | 旧アプリは外部のログイン Web 画面を開く方式だった。メールでのログインは、旧アプリでは未実装だった |
| 「ユーザー名の登録」画面を追加 | 新しい backend では、アプリ内でユーザー名を登録する必要がある |
| 「アカウントを新規登録」「パスワード再設定」を追加 | メール＋パスワードで使うために必要 |
| ユーザーのアイコンは、名前の頭文字を表示 | 新しい backend には、アイコン画像の仕組みがない |
| 地図を、MapKit から OpenStreetMap（flutter_map）に変更 | iOS 専用の MapKit は Flutter では使えない |
| プライベート範囲の円を、実際の半径（メートル）で描画 | 旧アプリは画面上の固定の大きさで、拡大・縮小しても範囲が合わなかった |
| プライベート範囲の編集で「戻る」を押すと、編集前の状態に戻す | 旧アプリは、置いたピンが残ったまま保存されてしまった |
| 承認・拒否・削除などの後に、一覧を読み直す | 旧アプリは、操作しても画面が更新されなかった |
| 「通知設定」のスイッチを、端末に保存し、通知に反映 | 旧アプリは、スイッチが何にも反映されなかった |
| パスワード入力を伏せ字にした | 旧アプリは、パスワードが見える状態だった |

旧アプリでも機能がなかった「プロフィール設定」「メールアドレス変更」「パスワード変更」は、項目だけを移植していて、タップしても何も起きない。
