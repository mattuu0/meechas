import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/ignore_area.dart';
import 'package:meecha/repository/api_client.dart';
import 'package:meecha/repository/friend_repository.dart';
import 'package:meecha/repository/location_repository.dart';
import 'package:meecha/repository/setting_repository.dart';
import 'package:meecha/repository/user_repository.dart';

import '../fakes.dart';
import 'api_client_test.dart' show jsonResponse;

/// 受け取ったリクエストを記録し、決めたレスポンスを返す、偽の backend。
class FakeBackend {
  FakeBackend(this._respond);

  final http.Response Function(http.Request request) _respond;
  final List<http.Request> requests = [];

  ApiClient get client => ApiClient(
    baseUrl: 'http://api.test',
    tokenProvider: FakeAccessTokenProvider(),
    httpClient: MockClient((request) async {
      requests.add(request);
      return _respond(request);
    }),
  );

  http.Request get last => requests.last;
}

void main() {
  group('UserRepository', () {
    test('fetchMe は自分のプロフィールを返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'user_id': 'id-1', 'username': 'alice'}),
      );

      final user = await UserRepository(backend.client).fetchMe();

      expect(backend.last.method, 'GET');
      expect(backend.last.url.path, '/user/me');
      expect(user!.username, 'alice');
    });

    test('fetchMe は未登録（404）なら null を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'message': '見つかりません'}, status: 404),
      );

      expect(await UserRepository(backend.client).fetchMe(), isNull);
    });

    test('fetchMe は 404 以外のエラーはそのまま投げる', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'message': '内部エラー'}, status: 500),
      );

      await expectLater(
        UserRepository(backend.client).fetchMe(),
        throwsA(isA<ApiException>()),
      );
    });

    test('register はユーザー名を POST する', () async {
      final backend = FakeBackend(
        (request) =>
            jsonResponse({'user_id': 'id-1', 'username': 'alice'}, status: 201),
      );

      final user = await UserRepository(backend.client).register('alice');

      expect(backend.last.method, 'POST');
      expect(backend.last.url.path, '/user/me');
      expect(jsonDecode(backend.last.body), {'username': 'alice'});
      expect(user.userId, 'id-1');
    });
  });

  group('FriendRepository', () {
    test('search は username をクエリで渡し、結果を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({
          'users': [
            {'user_id': 'a', 'username': 'alice'},
          ],
        }),
      );

      final users = await FriendRepository(backend.client).search('ali');

      expect(backend.last.method, 'GET');
      expect(backend.last.url.path, '/friend/search');
      expect(backend.last.url.queryParameters, {'username': 'ali'});
      expect(users.single.username, 'alice');
    });

    test('申請・承認・拒否・取り消し・削除は、対応する URL に user_id を POST する', () async {
      final backend = FakeBackend((request) => http.Response('', 204));
      final repository = FriendRepository(backend.client);

      await repository.send('u1');
      await repository.accept('u2');
      await repository.reject('u3');
      await repository.cancel('u4');
      await repository.delete('u5');

      expect(backend.requests.map((request) => request.method).toSet(), {
        'POST',
      });
      expect(backend.requests.map((request) => request.url.path), [
        '/friend/send',
        '/friend/accept',
        '/friend/reject',
        '/friend/cancel',
        '/friend/delete',
      ]);
      expect(
        backend.requests.map((request) => jsonDecode(request.body)['user_id']),
        ['u1', 'u2', 'u3', 'u4', 'u5'],
      );
    });

    test('list はフレンドの一覧を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({
          'friends': [
            {
              'user_id': 'a',
              'username': 'alice',
              'since': '2026-11-27T00:00:00Z',
            },
          ],
        }),
      );

      final friends = await FriendRepository(backend.client).list();

      expect(backend.last.url.path, '/friend/list');
      expect(friends.single.userId, 'a');
    });

    test('requests は届いた申請と送った申請を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({
          'received': [
            {
              'user_id': 'a',
              'username': 'alice',
              'requested_at': '2026-11-27T00:00:00Z',
            },
          ],
          'sent': [],
        }),
      );

      final requests = await FriendRepository(backend.client).requests();

      expect(backend.last.url.path, '/friend/requests');
      expect(requests.received.single.username, 'alice');
      expect(requests.sent, isEmpty);
    });

    test('エラーは ApiException として投げられる', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'message': 'すでに申請中、またはフレンドです'}, status: 409),
      );

      await expectLater(
        FriendRepository(backend.client).send('u1'),
        throwsA(
          isA<ApiException>().having(
            (error) => error.statusCode,
            'statusCode',
            409,
          ),
        ),
      );
    });
  });

  group('SettingRepository', () {
    test('getRadius は radius_meters を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'radius_meters': 500}),
      );

      expect(await SettingRepository(backend.client).getRadius(), 500);
      expect(backend.last.url.path, '/setting/radius');
    });

    test('updateRadius は PUT で radius_meters を送る', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({'radius_meters': 3000}),
      );

      await SettingRepository(backend.client).updateRadius(3000);

      expect(backend.last.method, 'PUT');
      expect(backend.last.url.path, '/setting/radius');
      expect(jsonDecode(backend.last.body), {'radius_meters': 3000});
    });

    test('getIgnoreAreas は除外範囲の一覧を返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({
          'ignores': [
            {
              'name': '自宅',
              'latitude': 35.1,
              'longitude': 139.2,
              'radius_meters': 200,
            },
          ],
        }),
      );

      final areas = await SettingRepository(backend.client).getIgnoreAreas();

      expect(backend.last.url.path, '/setting/ignores');
      expect(areas.single.name, '自宅');
      expect(areas.single.radiusMeters, 200);
    });

    test('replaceIgnoreAreas は PUT で一覧をすべて送る', () async {
      final backend = FakeBackend((request) => jsonResponse({'ignores': []}));

      await SettingRepository(backend.client).replaceIgnoreAreas(const [
        IgnoreArea(
          name: '会社',
          latitude: 35.0,
          longitude: 139.0,
          radiusMeters: 500,
        ),
      ]);

      expect(backend.last.method, 'PUT');
      expect(jsonDecode(backend.last.body), {
        'ignores': [
          {
            'name': '会社',
            'latitude': 35.0,
            'longitude': 139.0,
            'radius_meters': 500,
          },
        ],
      });
    });

    test('replaceIgnoreAreas に空の一覧を渡すと、全削除として送る', () async {
      final backend = FakeBackend((request) => jsonResponse({'ignores': []}));

      await SettingRepository(backend.client).replaceIgnoreAreas(const []);

      expect(jsonDecode(backend.last.body), {'ignores': []});
    });
  });

  group('LocationRepository', () {
    test('post は緯度経度を送り、近くのフレンドを返す', () async {
      final backend = FakeBackend(
        (request) => jsonResponse({
          'shared': true,
          'friends': [
            {
              'user_id': 'a',
              'username': 'alice',
              'distance_meters': 50,
              'latitude': 35.0,
              'longitude': 139.0,
            },
          ],
        }),
      );

      final result = await LocationRepository(backend.client)
          .post(35.68, 139.76);

      expect(backend.last.method, 'POST');
      expect(backend.last.url.path, '/location/post');
      expect(jsonDecode(backend.last.body), {
        'latitude': 35.68,
        'longitude': 139.76,
      });
      expect(result.shared, isTrue);
      expect(result.friends.single.username, 'alice');
    });
  });
}
