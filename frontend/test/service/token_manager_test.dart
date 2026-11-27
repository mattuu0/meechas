import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/repository/auth_api.dart';
import 'package:meecha/service/token_manager.dart';

import '../fakes.dart';
import '../repository/api_client_test.dart' show jsonResponse;

void main() {
  /// ログインのたびに別のトークンを返す、偽の auth。呼ばれた回数は loginCount に入る。
  late int loginCount;
  late http.Request lastRequest;
  late FakeAuthGateway gateway;
  late DateTime currentTime;

  TokenManager createManager({
    int expiresInSeconds = 3600,
    bool failLogin = false,
  }) {
    loginCount = 0;
    final authApi = AuthApi(
      baseUrl: 'http://auth.test',
      httpClient: MockClient((request) async {
        loginCount++;
        lastRequest = request;
        if (failLogin) {
          return jsonResponse({'message': '認証に失敗しました'}, status: 401);
        }
        return jsonResponse({
          'access_token': 'token-$loginCount',
          'token_type': 'Bearer',
          'expires_in': expiresInSeconds,
          'user_id': 'user-1',
        });
      }),
    );
    return TokenManager(
      gateway: gateway,
      authApi: authApi,
      now: () => currentTime,
    );
  }

  setUp(() {
    gateway = FakeAuthGateway(signedIn: true);
    currentTime = DateTime.utc(2026, 11, 27, 12);
  });

  test('認証基盤のトークンを auth に渡して、アクセストークンを取得する', () async {
    final manager = createManager();

    final token = await manager.getAccessToken();

    expect(token, 'token-1');
    expect(lastRequest.body, contains('"provider":"fake"'));
    expect(lastRequest.body, contains('"token":"credential"'));
  });

  test('有効期間内は、auth に問い合わせずにキャッシュを返す', () async {
    final manager = createManager();

    await manager.getAccessToken();
    currentTime = currentTime.add(const Duration(minutes: 30));
    final token = await manager.getAccessToken();

    expect(token, 'token-1');
    expect(loginCount, 1);
  });

  test('期限の 1 分前になったら、期限切れとみなして取り直す', () async {
    final manager = createManager();

    await manager.getAccessToken();
    currentTime = currentTime.add(
      const Duration(hours: 1) - TokenManager.expiryMargin,
    );
    final token = await manager.getAccessToken();

    expect(token, 'token-2');
    expect(loginCount, 2);
  });

  test('同時に呼ばれても、auth へのログインは 1 回だけ', () async {
    final manager = createManager();

    final tokens = await Future.wait([
      manager.getAccessToken(),
      manager.getAccessToken(),
      manager.getAccessToken(),
    ]);

    expect(tokens, ['token-1', 'token-1', 'token-1']);
    expect(loginCount, 1);
  });

  test('clear すると、次の呼び出しで取り直す', () async {
    final manager = createManager();

    await manager.getAccessToken();
    manager.clear();
    final token = await manager.getAccessToken();

    expect(token, 'token-2');
  });

  test('ログインしていなければ、auth に問い合わせず null を返す', () async {
    gateway.signedIn = false;
    final manager = createManager();

    expect(await manager.getAccessToken(), isNull);
    expect(loginCount, 0);
  });

  test('auth がエラーを返したら、ApiException を投げ、次回は取り直す', () async {
    final failing = createManager(failLogin: true);

    await expectLater(failing.getAccessToken(), throwsA(isA<ApiException>()));
    await expectLater(failing.getAccessToken(), throwsA(isA<ApiException>()));
    expect(loginCount, 2);
  });
}
