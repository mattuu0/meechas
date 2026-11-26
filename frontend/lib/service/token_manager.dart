import '../repository/access_token_provider.dart';
import '../repository/auth_api.dart';
import 'auth_gateway.dart';

/// アクセストークンを取得・保持する。旧アプリの AuthTokenManager に相当する。
///
/// 1. 保持しているトークンが有効ならそれを返す
/// 2. 無効なら、認証基盤のトークン（Firebase の ID トークンなど）を auth に渡して取り直す
///
/// auth のアクセストークンは期限が切れても、認証基盤側のセッションが残っていれば、
/// 利用者に再ログインさせずに自動で取り直せる。
class TokenManager implements AccessTokenProvider {
  TokenManager({
    required this._gateway,
    required this._authApi,
    DateTime Function()? now,
  }) : _now = now ?? DateTime.now;

  /// 期限のこの時間前になったら、期限切れとみなして取り直す。
  static const Duration expiryMargin = Duration(minutes: 1);

  final AuthGateway _gateway;
  final AuthApi _authApi;
  final DateTime Function() _now;

  String? _accessToken;
  DateTime? _expiresAt;

  /// 取得処理の最中なら、その Future。位置情報の送信と画面の操作が同時にトークンを
  /// 要求しても、auth へのログインが重複しないようにする。
  Future<String?>? _inFlight;

  @override
  Future<String?> getAccessToken() {
    if (_isCacheValid) {
      return Future.value(_accessToken);
    }
    return _inFlight ??= _fetch().whenComplete(() => _inFlight = null);
  }

  @override
  void clear() {
    _accessToken = null;
    _expiresAt = null;
  }

  bool get _isCacheValid {
    final expiresAt = _expiresAt;
    return _accessToken != null &&
        expiresAt != null &&
        _now().isBefore(expiresAt.subtract(expiryMargin));
  }

  Future<String?> _fetch() async {
    final credential = await _gateway.loadCredential();
    if (credential == null) {
      return null;
    }

    final result = await _authApi.login(_gateway.providerName, credential);
    _accessToken = result.accessToken;
    _expiresAt = _now().add(result.expiresIn);
    return _accessToken;
  }
}
