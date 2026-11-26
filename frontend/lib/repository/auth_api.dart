import 'dart:convert';

import 'package:http/http.dart' as http;

import '../model/api_exception.dart';

/// auth サービスのログイン結果。
class LoginResult {
  const LoginResult({
    required this.accessToken,
    required this.expiresIn,
    required this.userId,
  });

  /// backend の API に付ける JWT。
  final String accessToken;

  /// 有効期間。
  final Duration expiresIn;

  /// meecha 内部のユーザー ID。
  final String userId;
}

/// auth サービスの API 呼び出し。
class AuthApi {
  AuthApi({required this.baseUrl, http.Client? httpClient})
      : _httpClient = httpClient ?? http.Client();

  /// auth サービスの URL（末尾のスラッシュなし）。
  final String baseUrl;

  final http.Client _httpClient;

  /// 認証基盤のトークンを渡して、meecha のアクセストークンを受け取る。
  Future<LoginResult> login(String provider, String token) async {
    final http.Response response;
    try {
      response = await _httpClient.post(
        Uri.parse('$baseUrl/auth/login'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({'provider': provider, 'token': token}),
      );
    } on Exception {
      throw const ApiException('サーバーに接続できませんでした');
    }

    final decoded = _decode(response);
    if (response.statusCode != 200) {
      final message = decoded['message'] is String
          ? decoded['message'] as String
          : 'ログインに失敗しました（${response.statusCode}）';
      throw ApiException(message, statusCode: response.statusCode);
    }

    return LoginResult(
      accessToken: decoded['access_token'] as String,
      expiresIn: Duration(seconds: (decoded['expires_in'] as num).toInt()),
      userId: decoded['user_id'] as String,
    );
  }

  /// レスポンスの本文を JSON として読む。読めなければ空のマップを返す。
  Map<String, dynamic> _decode(http.Response response) {
    try {
      final decoded = jsonDecode(utf8.decode(response.bodyBytes));
      return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
    } on FormatException {
      return <String, dynamic>{};
    }
  }
}
