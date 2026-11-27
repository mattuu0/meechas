import 'auth_gateway.dart';
import 'secure_store.dart';

/// 開発用の [AuthGateway]。Firebase なしで、ローカルの backend を試すために使う。
///
/// 入力したメールアドレス（Google ボタンなら固定の名前）を、そのままユーザーの識別子として
/// auth の `dev` プロバイダーに渡す。誰でも他人になりすませるので、本番では使わない。
class DevAuthGateway implements AuthGateway {
  DevAuthGateway(this._store);

  /// 保存先のキー。
  static const String credentialKey = 'dev_credential';

  /// Google ボタンを押したときに使う、開発用の識別子。
  static const String googleDevIdentity = 'google-dev-user';

  final SecureStore _store;

  @override
  String get providerName => 'dev';

  @override
  Future<bool> isSignedIn() async => (await _store.read(credentialKey)) != null;

  @override
  Future<String?> loadCredential() => _store.read(credentialKey);

  @override
  Future<void> signInWithEmail(String email, String password) async {
    final identity = email.trim();
    if (identity.isEmpty) {
      throw const AuthException('メールアドレスを入力してください');
    }
    await _store.write(credentialKey, identity);
  }

  @override
  Future<void> signUpWithEmail(String email, String password) =>
      signInWithEmail(email, password);

  @override
  Future<void> signInWithGoogle() =>
      _store.write(credentialKey, googleDevIdentity);

  @override
  Future<void> sendPasswordReset(String email) async {
    throw const AuthException('開発モードではパスワード再設定は使えません');
  }

  @override
  Future<bool> hasPassword() async => false;

  @override
  Future<void> changeEmail({
    required String newEmail,
    required String currentPassword,
  }) async {
    throw const AuthException('開発モードではメールアドレスを変更できません');
  }

  @override
  Future<void> changePassword({
    required String currentPassword,
    required String newPassword,
  }) async {
    throw const AuthException('開発モードではパスワードを変更できません');
  }

  @override
  Future<void> signOut() => _store.delete(credentialKey);
}
