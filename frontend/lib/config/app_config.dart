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

  /// backend（api）の URL。既定: http://r620.saury-wage.ts.net:28080
  final String apiBaseUrl;

  /// auth サービスの URL。既定: http://r620.saury-wage.ts.net:28081
  final String authBaseUrl;

  /// ログインに使う認証基盤。
  final AuthMode authMode;

  /// 位置情報を backend に送る間隔。旧アプリと同じ 3 秒。
  final Duration locationPostInterval;

  /// ビルド時の --dart-define と実行環境から設定を作る。
  factory AppConfig.fromEnvironment() {
    // 既定の接続先は Tailscale 上の開発サーバー（docker-compose の API_PORT / AUTH_PORT）。
    // 別の場所につなぐときは --dart-define=API_BASE_URL=... / AUTH_BASE_URL=... で上書きする。
    const defaultHost = 'r620.saury-wage.ts.net';

    const apiBaseUrl = String.fromEnvironment('API_BASE_URL');
    const authBaseUrl = String.fromEnvironment('AUTH_BASE_URL');
    const authModeName = String.fromEnvironment(
      'AUTH_MODE',
      defaultValue: 'firebase',
    );

    return AppConfig(
      apiBaseUrl: apiBaseUrl.isEmpty ? 'http://$defaultHost:28080' : apiBaseUrl,
      authBaseUrl: authBaseUrl.isEmpty
          ? 'http://$defaultHost:28081'
          : authBaseUrl,
      authMode: authModeName == 'dev' ? AuthMode.dev : AuthMode.firebase,
      locationPostInterval: const Duration(seconds: 3),
    );
  }
}
