/// ログイン操作に失敗したことを表す例外。
class AuthException implements Exception {
  const AuthException(this.message, {this.isCancelled = false});

  /// 画面に表示してよいメッセージ。
  final String message;

  /// 利用者が自分でキャンセルした場合は true（エラー表示は不要）。
  final bool isCancelled;

  @override
  String toString() => 'AuthException: $message';
}

/// 外部の認証基盤（Firebase など）とのやり取りを隠すインターフェース。
///
/// アプリの他の部分は、Firebase を直接は知らない。
/// 認証基盤を変更・追加しても、この実装を差し替えるだけで済む。
abstract class AuthGateway {
  /// auth サービスの `/auth/login` に渡す provider の名前（"firebase" や "dev"）。
  String get providerName;

  /// すでにログインしている（前回のセッションが残っている）かどうか。
  Future<bool> isSignedIn();

  /// auth サービスに渡す、認証基盤のトークンを返す（Firebase の ID トークンなど）。
  /// ログインしていなければ null。
  Future<String?> loadCredential();

  /// メールアドレスとパスワードでログインする。
  Future<void> signInWithEmail(String email, String password);

  /// メールアドレスとパスワードで新規登録する（登録後はログイン済みになる）。
  Future<void> signUpWithEmail(String email, String password);

  /// Google アカウントでログインする。
  Future<void> signInWithGoogle();

  /// パスワード再設定のメールを送る。
  Future<void> sendPasswordReset(String email);

  /// ログアウトする。
  Future<void> signOut();
}
