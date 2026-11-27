import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/repository/api_client.dart';

import '../fakes.dart';

/// JSON のレスポンスを作る補助関数。日本語が文字化けしないよう、UTF-8 で返す。
http.Response jsonResponse(Object body, {int status = 200}) {
  return http.Response.bytes(
    utf8.encode(jsonEncode(body)),
    status,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );
}

void main() {
  test('Bearer トークンと JSON ヘッダーを付けて送る', () async {
    late http.Request received;
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(token: 'abc'),
      httpClient: MockClient((request) async {
        received = request;
        return jsonResponse({'ok': true});
      }),
    );

    final body = await client.get('/ping', query: {'name': '山田'});

    expect(body, {'ok': true});
    expect(received.method, 'GET');
    expect(
      received.url.toString(),
      'http://api.test/ping?name=%E5%B1%B1%E7%94%B0',
    );
    expect(received.headers['Authorization'], 'Bearer abc');
    expect(received.headers['Content-Type'], contains('application/json'));
  });

  test('POST と PUT は本文を JSON で送る', () async {
    final requests = <http.Request>[];
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient((request) async {
        requests.add(request);
        return jsonResponse({});
      }),
    );

    await client.post('/a', body: {'user_id': 'x'});
    await client.put('/b', body: {'radius_meters': 500});

    expect(requests[0].method, 'POST');
    expect(jsonDecode(requests[0].body), {'user_id': 'x'});
    expect(requests[1].method, 'PUT');
    expect(jsonDecode(requests[1].body), {'radius_meters': 500});
  });

  test('204 No Content は null を返す', () async {
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient((request) async => http.Response('', 204)),
    );

    expect(await client.post('/friend/send', body: {'user_id': 'x'}), isNull);
  });

  test('エラーレスポンスの message を ApiException にする', () async {
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient(
        (request) async => jsonResponse({'message': 'すでにフレンドです'}, status: 409),
      ),
    );

    await expectLater(
      client.post('/friend/send', body: {'user_id': 'x'}),
      throwsA(
        isA<ApiException>()
            .having((error) => error.statusCode, 'statusCode', 409)
            .having((error) => error.message, 'message', 'すでにフレンドです'),
      ),
    );
  });

  test('JSON ではないエラーレスポンスは、ステータスコード入りの既定メッセージにする', () async {
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient(
        (request) async => http.Response('<html>Bad Gateway</html>', 502),
      ),
    );

    await expectLater(
      client.get('/x'),
      throwsA(
        isA<ApiException>().having(
          (error) => error.message,
          'message',
          contains('502'),
        ),
      ),
    );
  });

  test('通信できないときは、接続エラーの ApiException にする', () async {
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient(
        (request) async => throw http.ClientException('offline'),
      ),
    );

    await expectLater(
      client.get('/x'),
      throwsA(
        isA<ApiException>()
            .having((error) => error.statusCode, 'statusCode', isNull)
            .having((error) => error.message, 'message', contains('接続')),
      ),
    );
  });

  test('トークンがなければ、通信せずに 401 の ApiException にする', () async {
    var requestCount = 0;
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(token: null),
      httpClient: MockClient((request) async {
        requestCount++;
        return jsonResponse({});
      }),
    );

    await expectLater(
      client.get('/x'),
      throwsA(
        isA<ApiException>().having(
          (error) => error.isUnauthorized,
          'isUnauthorized',
          isTrue,
        ),
      ),
    );
    expect(requestCount, 0);
  });

  test('401 を受け取ったら、トークンを取り直して 1 回だけやり直す', () async {
    final tokenProvider = FakeAccessTokenProvider();
    var requestCount = 0;
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: tokenProvider,
      httpClient: MockClient((request) async {
        requestCount++;
        // 1 回目は 401、2 回目は成功。
        return requestCount == 1
            ? jsonResponse({'message': '期限切れ'}, status: 401)
            : jsonResponse({'ok': true});
      }),
    );

    final body = await client.get('/x');

    expect(body, {'ok': true});
    expect(requestCount, 2);
    expect(tokenProvider.clearCount, 1);
  });

  test('やり直しても 401 なら、ApiException にして、それ以上は繰り返さない', () async {
    var requestCount = 0;
    final client = ApiClient(
      baseUrl: 'http://api.test',
      tokenProvider: FakeAccessTokenProvider(),
      httpClient: MockClient((request) async {
        requestCount++;
        return jsonResponse({'message': 'トークンが無効です'}, status: 401);
      }),
    );

    await expectLater(
      client.get('/x'),
      throwsA(
        isA<ApiException>().having(
          (error) => error.isUnauthorized,
          'isUnauthorized',
          isTrue,
        ),
      ),
    );
    expect(requestCount, 2);
  });
}
