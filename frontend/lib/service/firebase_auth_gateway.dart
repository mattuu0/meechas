import 'package:firebase_auth/firebase_auth.dart';
import 'package:google_sign_in/google_sign_in.dart';

import 'auth_gateway.dart';

/// Firebase Authentication を使った [AuthGateway]。
class FirebaseAuthGateway implements AuthGateway {
  FirebaseAuthGateway({FirebaseAuth? firebaseAuth, GoogleSignIn? googleSignIn})
    : _firebaseAuth = firebaseAuth ?? FirebaseAuth.instance,
      _googleSignIn = googleSignIn ?? GoogleSignIn.instance;

  final FirebaseAuth _firebaseAuth;
  final GoogleSignIn _googleSignIn;

  /// google_sign_in の初期化は 1 回だけ行えばよいので、済んだかどうかを覚えておく。
  bool _isGoogleInitialized = false;

  @override
  String get providerName => 'firebase';

  @override
  Future<bool> isSignedIn() async => _firebaseAuth.currentUser != null;

  @override
  Future<String?> loadCredential() async {
    // 期限切れが近ければ、Firebase が自動で更新した ID トークンを返す。
    return _firebaseAuth.currentUser?.getIdToken();
  }

  @override
  Future<void> signInWithEmail(String email, String password) {
    return _run(
      () => _firebaseAuth.signInWithEmailAndPassword(
        email: email,
        password: password,
      ),
    );
  }

  @override
  Future<void> signUpWithEmail(String email, String password) {
    return _run(
      () => _firebaseAuth.createUserWithEmailAndPassword(
        email: email,
        password: password,
      ),
    );
  }

  @override
  Future<void> signInWithGoogle() async {
    try {
      if (!_isGoogleInitialized) {
        await _googleSignIn.initialize();
        _isGoogleInitialized = true;
      }
      final account = await _googleSignIn.authenticate();
      final idToken = account.authentication.idToken;
      final credential = GoogleAuthProvider.credential(idToken: idToken);
      await _firebaseAuth.signInWithCredential(credential);
    } on GoogleSignInException catch (error) {
      if (error.code == GoogleSignInExceptionCode.canceled) {
        throw const AuthException('キャンセルしました', isCancelled: true);
      }
      throw const AuthException('Google ログインに失敗しました');
    } on FirebaseAuthException catch (error) {
      throw AuthException(_messageFor(error));
    }
  }

  @override
  Future<void> sendPasswordReset(String email) {
    return _run(() => _firebaseAuth.sendPasswordResetEmail(email: email));
  }

  @override
  Future<bool> hasPassword() async {
    final user = _firebaseAuth.currentUser;
    return user != null &&
        user.providerData.any((info) => info.providerId == 'password');
  }

  @override
  Future<void> changeEmail({
    required String newEmail,
    required String currentPassword,
  }) {
    return _run(() async {
      final user = await _reauthenticate(currentPassword);
      await user.verifyBeforeUpdateEmail(newEmail.trim());
      return null;
    });
  }

  @override
  Future<void> changePassword({
    required String currentPassword,
    required String newPassword,
  }) {
    return _run(() async {
      final user = await _reauthenticate(currentPassword);
      await user.updatePassword(newPassword);
      return null;
    });
  }

  /// 現在のパスワードで再認証する（メール・パスワードの変更に必要）。
  Future<User> _reauthenticate(String currentPassword) async {
    final user = _firebaseAuth.currentUser;
    final email = user?.email;
    if (user == null || email == null) {
      throw const AuthException('ログインし直してください');
    }
    await user.reauthenticateWithCredential(
      EmailAuthProvider.credential(email: email, password: currentPassword),
    );
    return user;
  }

  @override
  Future<void> signOut() async {
    await _firebaseAuth.signOut();
    if (_isGoogleInitialized) {
      await _googleSignIn.signOut();
    }
  }

  /// Firebase の操作を実行し、FirebaseAuthException を日本語メッセージの [AuthException] に変換する。
  Future<void> _run(Future<Object?> Function() action) async {
    try {
      await action();
    } on FirebaseAuthException catch (error) {
      throw AuthException(_messageFor(error));
    }
  }

  /// Firebase のエラーコードを、画面に出す日本語メッセージに変換する。
  String _messageFor(FirebaseAuthException error) {
    switch (error.code) {
      case 'invalid-email':
        return 'メールアドレスの形式が正しくありません';
      case 'user-not-found':
      case 'wrong-password':
      case 'invalid-credential':
        return 'メールアドレスまたはパスワードが違います';
      case 'email-already-in-use':
        return 'このメールアドレスはすでに使われています';
      case 'requires-recent-login':
        return 'ログインし直してからやり直してください';
      case 'operation-not-allowed':
        return 'この操作は許可されていません';
      case 'weak-password':
        return 'パスワードは 6 文字以上にしてください';
      case 'too-many-requests':
        return '試行回数が多すぎます。しばらくしてからやり直してください';
      case 'network-request-failed':
        return 'ネットワークに接続できませんでした';
      default:
        return 'ログインに失敗しました（${error.code}）';
    }
  }
}
