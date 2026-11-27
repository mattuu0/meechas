import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/repository/auth_api.dart';

import 'api_client_test.dart' show jsonResponse;

void main() {
  test('provider と token を送り、アクセストークンを受け取る', () async {
    late http.Request received;
    final authApi = AuthApi(
      baseUrl: 'http://auth.test',
      httpClient: MockClient((request) async {
        received = request;
        return jsonResponse({
          'access_token': 'jwt-token',
          'token_type': 'Bearer',
          'expires_in': 3600,
          'user_id': 'user-1',
        });
      }),
    );

    final result = await authApi.login('firebase', 'firebase-id-token');

    expect(received.method, 'POST');
    expect(received.url.toString(), 'http://auth.test/auth/login');
    expect(jsonDecode(received.body), {
      'provider': 'firebase',
      'token': 'firebase-id-token',
    });
    expect(result.accessToken, 'jwt-token');
    expect(result.expiresIn, const Duration(hours: 1));
    expect(result.userId, 'user-1');
  });

  test('エラーのときは message を ApiException にする', () async {
    final authApi = AuthApi(
      baseUrl: 'http://auth.test',
      httpClient: MockClient(
        (request) async =>
            jsonResponse({'message': 'Firebase のトークンを検証できませんでした'}, status: 401),
      ),
    );

    await expectLater(
      authApi.login('firebase', 'bad'),
      throwsA(
        isA<ApiException>()
            .having((error) => error.statusCode, 'statusCode', 401)
            .having((error) => error.message, 'message', contains('Firebase')),
      ),
    );
  });

  test('通信できないときは、接続エラーの ApiException にする', () async {
    final authApi = AuthApi(
      baseUrl: 'http://auth.test',
      httpClient: MockClient(
        (request) async => throw http.ClientException('offline'),
      ),
    );

    await expectLater(
      authApi.login('dev', 'alice'),
      throwsA(isA<ApiException>()),
    );
  });
}
