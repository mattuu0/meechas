import 'dart:convert';

import 'package:http/http.dart' as http;

import '../model/api_exception.dart';
import 'access_token_provider.dart';

/// backend（api）への HTTP 通信をまとめたクライアント。
///
/// - `Authorization: Bearer <アクセストークン>` を付ける
/// - JSON の送受信を行う
/// - エラーレスポンス（`{"message": "..."}`）を [ApiException] に変換する
/// - 401 を受け取ったら、トークンを取り直して 1 回だけやり直す
class ApiClient {
  ApiClient({
    required this.baseUrl,
    required this._tokenProvider,
    http.Client? httpClient,
  }) : _httpClient = httpClient ?? http.Client();

  /// backend の URL（末尾のスラッシュなし）。
  final String baseUrl;

  final AccessTokenProvider _tokenProvider;
  final http.Client _httpClient;

  /// GET リクエストを送り、JSON をデコードして返す。
  Future<dynamic> get(String path, {Map<String, String>? query}) {
    return _send('GET', path, query: query);
  }

  /// POST リクエストを送る。レスポンスが 204 の場合は null を返す。
  Future<dynamic> post(String path, {Map<String, dynamic>? body}) {
    return _send('POST', path, body: body);
  }

  /// PUT リクエストを送る。
  Future<dynamic> put(String path, {Map<String, dynamic>? body}) {
    return _send('PUT', path, body: body);
  }

  Future<dynamic> _send(
    String method,
    String path, {
    Map<String, String>? query,
    Map<String, dynamic>? body,
    bool canRetry = true,
  }) async {
    final token = await _tokenProvider.getAccessToken();
    if (token == null) {
      throw const ApiException('ログインしていません', statusCode: 401);
    }

    final uri = Uri.parse('$baseUrl$path').replace(queryParameters: query);
    final request = http.Request(method, uri)
      ..headers['Authorization'] = 'Bearer $token'
      ..headers['Content-Type'] = 'application/json';
    if (body != null) {
      request.body = jsonEncode(body);
    }

    final http.Response response;
    try {
      response = await http.Response.fromStream(
        await _httpClient.send(request),
      );
    } on Exception {
      // 圏外・サーバー停止など。
      throw const ApiException('サーバーに接続できませんでした');
    }

    // トークンが期限切れの可能性があるので、取り直して 1 回だけやり直す。
    if (response.statusCode == 401 && canRetry) {
      _tokenProvider.clear();
      return _send(method, path, query: query, body: body, canRetry: false);
    }

    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw ApiException(
        _errorMessage(response),
        statusCode: response.statusCode,
      );
    }
    if (response.statusCode == 204 || response.body.isEmpty) {
      return null;
    }
    return jsonDecode(utf8.decode(response.bodyBytes));
  }

  /// エラーレスポンスから、画面に出すメッセージを取り出す。
  String _errorMessage(http.Response response) {
    try {
      final decoded = jsonDecode(utf8.decode(response.bodyBytes));
      if (decoded is Map<String, dynamic> && decoded['message'] is String) {
        return decoded['message'] as String;
      }
    } on FormatException {
      // JSON ではないレスポンスは、下の既定のメッセージを使う。
    }
    return 'エラーが発生しました（${response.statusCode}）';
  }
}
