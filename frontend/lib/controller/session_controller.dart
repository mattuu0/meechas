import 'package:flutter/foundation.dart';

import '../model/api_exception.dart';
import '../model/app_user.dart';
import '../repository/access_token_provider.dart';
import '../repository/user_repository.dart';
import '../service/auth_gateway.dart';

/// アプリ全体のログイン状態。
enum SessionStatus {
  /// 起動時の読み込み中。
  loading,

  /// 起動時の読み込みに失敗した。
  error,

  /// ログインしていない（ログイン画面を表示する）。
  loggedOut,

  /// ログインしたが、まだユーザー名（プロフィール）を登録していない。
  needsProfile,

  /// ログイン済みで、プロフィールも登録済み（メイン画面を表示する）。
  loggedIn,
}

/// ログイン状態と、自分のプロフィールを管理する。旧アプリの isLoggedState と FetchInfo に相当する。
class SessionController extends ChangeNotifier {
  SessionController({
    required this._gateway,
    required this._tokenProvider,
    required this._userRepository,
    this.onSignedIn,
    this.onSignedOut,
  });

  final AuthGateway _gateway;
  final AccessTokenProvider _tokenProvider;
  final UserRepository _userRepository;

  /// ログインが完了した（メイン画面に入る）ときに呼ばれる。位置情報の監視の開始などに使う。
  final VoidCallback? onSignedIn;

  /// ログアウトしたときに呼ばれる。位置情報の監視の停止などに使う。
  final VoidCallback? onSignedOut;

  SessionStatus _status = SessionStatus.loading;
  AppUser? _user;
  bool _isBusy = false;
  String? _errorMessage;
  String? _noticeMessage;

  SessionStatus get status => _status;

  /// ログイン中の自分のプロフィール。ログインしていなければ null。
  AppUser? get user => _user;

  /// ログインや登録の処理中かどうか（ボタンの二重押しを防ぐ）。
  bool get isBusy => _isBusy;

  /// フォームの下に表示するエラーメッセージ。
  String? get errorMessage => _errorMessage;

  /// フォームの下に表示するお知らせ（パスワード再設定メールを送った、など）。
  String? get noticeMessage => _noticeMessage;

  /// 起動時に呼ぶ。前回のログインが残っていれば、プロフィールを読み込む。
  Future<void> initialize() async {
    _status = SessionStatus.loading;
    notifyListeners();

    if (!await _gateway.isSignedIn()) {
      _status = SessionStatus.loggedOut;
      notifyListeners();
      return;
    }
    await _loadProfile();
  }

  /// メールアドレスとパスワードでログインする。
  Future<void> signInWithEmail(String email, String password) {
    return _runLogin(() => _gateway.signInWithEmail(email, password));
  }

  /// メールアドレスとパスワードで新規登録する。
  Future<void> signUpWithEmail(String email, String password) {
    return _runLogin(() => _gateway.signUpWithEmail(email, password));
  }

  /// Google アカウントでログインする。
  Future<void> signInWithGoogle() {
    return _runLogin(_gateway.signInWithGoogle);
  }

  /// パスワード再設定のメールを送る。
  Future<void> sendPasswordReset(String email) async {
    _clearMessages();
    if (email.trim().isEmpty) {
      _errorMessage = 'メールアドレスを入力してください';
      notifyListeners();
      return;
    }
    try {
      await _gateway.sendPasswordReset(email.trim());
      _noticeMessage = 'パスワード再設定のメールを送りました';
    } on AuthException catch (error) {
      _errorMessage = error.message;
    }
    notifyListeners();
  }

  /// 初回ログイン後に、ユーザー名を登録する。
  Future<void> registerProfile(String username) async {
    _clearMessages();
    _isBusy = true;
    notifyListeners();

    try {
      _user = await _userRepository.register(username.trim());
      _status = SessionStatus.loggedIn;
      onSignedIn?.call();
    } on ApiException catch (error) {
      _errorMessage = error.message;
    }

    _isBusy = false;
    notifyListeners();
  }

  /// ユーザー名を変更する。失敗したらエラーメッセージを返す。
  Future<String?> updateUsername(String username) async {
    try {
      _user = await _userRepository.updateUsername(username.trim());
      notifyListeners();
      return null;
    } on ApiException catch (error) {
      return error.message;
    }
  }

  /// アイコン（絵文字）を変更する。失敗したらエラーメッセージを返す。
  Future<String?> updateIcon(String icon) async {
    try {
      _user = await _userRepository.updateIcon(icon.trim());
      notifyListeners();
      return null;
    } on ApiException catch (error) {
      return error.message;
    }
  }

  /// パスワードを持つアカウント（メール登録）かどうか。
  Future<bool> hasPassword() => _gateway.hasPassword();

  /// メールアドレスを変更する。失敗したらエラーメッセージを返す。
  Future<String?> changeEmail(String newEmail, String currentPassword) async {
    try {
      await _gateway.changeEmail(
        newEmail: newEmail,
        currentPassword: currentPassword,
      );
      return null;
    } on AuthException catch (error) {
      return error.message;
    }
  }

  /// パスワードを変更する。失敗したらエラーメッセージを返す。
  Future<String?> changePassword(
    String currentPassword,
    String newPassword,
  ) async {
    try {
      await _gateway.changePassword(
        currentPassword: currentPassword,
        newPassword: newPassword,
      );
      return null;
    } on AuthException catch (error) {
      return error.message;
    }
  }

  /// ログアウトする。
  Future<void> signOut() async {
    await _gateway.signOut();
    _tokenProvider.clear();
    _user = null;
    _clearMessages();
    _status = SessionStatus.loggedOut;
    onSignedOut?.call();
    notifyListeners();
  }

  /// ログイン操作（メール・Google 共通）を実行し、成功したらプロフィールを読み込む。
  Future<void> _runLogin(Future<void> Function() action) async {
    _clearMessages();
    _isBusy = true;
    notifyListeners();

    try {
      await action();
      await _loadProfile();
    } on AuthException catch (error) {
      // 利用者が自分でキャンセルした場合は、エラーを表示しない。
      if (!error.isCancelled) {
        _errorMessage = error.message;
      }
    }

    _isBusy = false;
    notifyListeners();
  }

  /// 自分のプロフィールを読み込み、状態を更新する。
  Future<void> _loadProfile() async {
    try {
      final user = await _userRepository.fetchMe();
      if (user == null) {
        _status = SessionStatus.needsProfile;
      } else {
        _user = user;
        _status = SessionStatus.loggedIn;
        onSignedIn?.call();
      }
    } on ApiException catch (error) {
      if (error.isUnauthorized) {
        // セッションが無効になっているので、ログインし直してもらう。
        await _gateway.signOut();
        _tokenProvider.clear();
        _status = SessionStatus.loggedOut;
        _errorMessage = 'ログインし直してください';
      } else {
        _status = SessionStatus.error;
        _errorMessage = error.message;
      }
    }
    notifyListeners();
  }

  void _clearMessages() {
    _errorMessage = null;
    _noticeMessage = null;
  }
}
