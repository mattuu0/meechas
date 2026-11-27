/// ログインに使う認証基盤の種類。
enum AuthMode {
  /// Firebase Authentication（メール＋パスワード、Google ログイン）。
  firebase,

  /// 開発用。入力した文字列をそのままユーザーの識別子として auth に渡す。
  /// auth 側が AUTH_DEV_MODE=true のときだけ使える。
  dev,
}

/// アプリ全体の設定。
///
/// 値は `flutter run --dart-define=API_BASE_URL=...` のようにビルド時に切り替えられる。
class AppConfig {
  const AppConfig({
    required this.apiBaseUrl,
    required this.authBaseUrl,
    required this.authMode,
    required this.locationPostInterval,
  });

  /// backend（api）の URL。既定: https://meecha.mattuu.com
  final String apiBaseUrl;

  /// auth サービスの URL。既定: https://meecha.mattuu.com（api と auth は同じホスト。/auth/ が auth に振り分けられる）
  final String authBaseUrl;

  /// ログインに使う認証基盤。
  final AuthMode authMode;

  /// 位置情報を backend に送る間隔。旧アプリと同じ 3 秒。
  final Duration locationPostInterval;

  /// ビルド時の --dart-define と実行環境から設定を作る。
  factory AppConfig.fromEnvironment() {
    // 既定の接続先は公開サーバー。api と auth は同じホストで、パスで振り分けられる（infra/nginx）。
    // ローカルの backend につなぐときは --dart-define=API_BASE_URL=... / AUTH_BASE_URL=... で上書きする。
    const defaultUrl = 'https://meecha.mattuu.com';

    const apiBaseUrl = String.fromEnvironment('API_BASE_URL');
    const authBaseUrl = String.fromEnvironment('AUTH_BASE_URL');
    const authModeName = String.fromEnvironment(
      'AUTH_MODE',
      defaultValue: 'firebase',
    );

    return AppConfig(
      apiBaseUrl: apiBaseUrl.isEmpty ? defaultUrl : apiBaseUrl,
      authBaseUrl: authBaseUrl.isEmpty ? defaultUrl : authBaseUrl,
      authMode: authModeName == 'dev' ? AuthMode.dev : AuthMode.firebase,
      locationPostInterval: const Duration(seconds: 3),
    );
  }
}
