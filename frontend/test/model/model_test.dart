import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/model/friend.dart';
import 'package:meecha/model/ignore_area.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/model/pending_request.dart';

void main() {
  group('AppUser', () {
    test('backend の JSON から作れる', () {
      final user = AppUser.fromJson({'user_id': 'id-1', 'username': 'alice'});

      expect(user.userId, 'id-1');
      expect(user.username, 'alice');
    });
  });

  group('Friend', () {
    test('日時を DateTime として読み取る', () {
      final friend = Friend.fromJson({
        'user_id': 'id-1',
        'username': 'bob',
        'since': '2026-11-27T01:02:03Z',
      });

      expect(friend.username, 'bob');
      expect(friend.since, DateTime.utc(2026, 11, 27, 1, 2, 3));
    });
  });

  group('FriendRequests', () {
    test('届いた申請と送った申請を分けて読み取る', () {
      final requests = FriendRequests.fromJson({
        'received': [
          {
            'user_id': 'a',
            'username': 'from_a',
            'requested_at': '2026-11-27T00:00:00Z',
          },
        ],
        'sent': [
          {
            'user_id': 'b',
            'username': 'to_b',
            'requested_at': '2026-11-27T00:00:00Z',
          },
          {
            'user_id': 'c',
            'username': 'to_c',
            'requested_at': '2026-11-27T00:00:00Z',
          },
        ],
      });

      expect(requests.received.map((request) => request.userId), ['a']);
      expect(requests.sent.map((request) => request.userId), ['b', 'c']);
    });

    test('一覧が欠けていても空として読み取る', () {
      final requests = FriendRequests.fromJson({});

      expect(requests.received, isEmpty);
      expect(requests.sent, isEmpty);
    });
  });

  group('LocationResult', () {
    test('近くのフレンドと、位置情報を読み取る', () {
      final result = LocationResult.fromJson({
        'shared': true,
        'friends': [
          {
            'user_id': 'a',
            'username': 'alice',
            'distance_meters': 120,
            'latitude': 35.5,
            'longitude': 139.25,
          },
        ],
      });

      expect(result.shared, isTrue);
      expect(result.friends, hasLength(1));
      expect(result.friends.first.distanceMeters, 120);
      expect(result.friends.first.latitude, 35.5);
      expect(result.friends.first.longitude, 139.25);
    });

    test('整数で返ってきた座標も double として読み取る', () {
      final friend = NearbyFriend.fromJson({
        'user_id': 'a',
        'username': 'alice',
        'distance_meters': 10,
        'latitude': 35,
        'longitude': 139,
      });

      expect(friend.latitude, 35.0);
      expect(friend.longitude, 139.0);
    });

    test('shared が false で、フレンドがいない結果も読み取れる', () {
      final result = LocationResult.fromJson({'shared': false, 'friends': []});

      expect(result.shared, isFalse);
      expect(result.friends, isEmpty);
    });
  });

  group('IgnoreArea', () {
    test('JSON との変換を往復しても同じ値になる', () {
      const area = IgnoreArea(
        name: '自宅',
        latitude: 35.1,
        longitude: 139.2,
        radiusMeters: 200,
      );

      final restored = IgnoreArea.fromJson(area.toJson());

      expect(restored.name, '自宅');
      expect(restored.latitude, 35.1);
      expect(restored.longitude, 139.2);
      expect(restored.radiusMeters, 200);
    });

    test('名前がなくても空文字として読み取る', () {
      final area = IgnoreArea.fromJson({
        'latitude': 35,
        'longitude': 139,
        'radius_meters': 50,
      });

      expect(area.name, '');
    });
  });

  group('ApiException', () {
    test('ステータスコードで認証エラーと未検出を判定できる', () {
      expect(const ApiException('x', statusCode: 401).isUnauthorized, isTrue);
      expect(const ApiException('x', statusCode: 404).isNotFound, isTrue);
      expect(const ApiException('x', statusCode: 500).isUnauthorized, isFalse);
      expect(const ApiException('x').isNotFound, isFalse);
    });
  });
}
