/// backend / auth が返したエラー、または通信の失敗を表す例外。
class ApiException implements Exception {
  const ApiException(this.message, {this.statusCode});

  /// 画面に表示してよいメッセージ。
  final String message;

  /// HTTP ステータスコード。通信自体に失敗した場合は null。
  final int? statusCode;

  /// 認証エラー（401）かどうか。
  bool get isUnauthorized => statusCode == 401;

  /// 対象が見つからないエラー（404）かどうか。
  bool get isNotFound => statusCode == 404;

  @override
  String toString() => 'ApiException($statusCode): $message';
}
