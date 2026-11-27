import 'dart:async';

import 'package:fake_async/fake_async.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/service/location_monitor.dart';
import 'package:meecha/service/location_provider.dart';

import '../fakes.dart';

const Duration interval = Duration(seconds: 3);

/// 監視に使う偽物一式。
class Harness {
  final FakeLocationProvider provider = FakeLocationProvider();
  final FakeLocationRepository repository = FakeLocationRepository();
  final FakeNotificationService notifications = FakeNotificationService();
  bool notificationEnabled = true;
  final List<LocationResult> receivedResults = [];

  late final LocationMonitor monitor = LocationMonitor(
    provider: provider,
    repository: repository,
    notificationService: notifications,
    interval: interval,
    isNotificationEnabled: () => notificationEnabled,
  );

  /// 監視を始めて、結果を receivedResults に記録する。
  void start(FakeAsync async) {
    monitor.results.listen(receivedResults.add);
    monitor.start();
    async.flushMicrotasks();
  }

  /// 現在地を 1 回流し、送信の間隔ぶん時間を進める。
  void moveAndWait(
    FakeAsync async, {
    double latitude = 35.0,
    double longitude = 139.0,
  }) {
    provider.controller.add(GeoPoint(latitude, longitude));
    async.elapse(interval);
  }
}

LocationResult resultOf(List<String> userIds) {
  return LocationResult(
    shared: true,
    friends: [for (final userId in userIds) nearbyFriend(userId)],
  );
}

void main() {
  test('位置情報の許可がなければ、監視を開始しない', () {
    fakeAsync((async) {
      final harness = Harness()..provider.permissionGranted = false;

      harness.start(async);

      expect(harness.monitor.isMonitoring, isFalse);
    });
  });

  test('現在地がまだ取得できていなければ、送信しない', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);

      async.elapse(interval * 3);

      expect(harness.repository.postedPoints, isEmpty);
    });
  });

  test('開始直後に現在地を 1 回取得して、位置の更新を待たずに location に反映する', () {
    fakeAsync((async) {
      final harness = Harness()
        ..provider.initialPosition = const GeoPoint(35.1, 139.1);

      harness.start(async);

      expect(harness.monitor.location.value, const GeoPoint(35.1, 139.1));
    });
  });

  test('最初の現在地より先に位置の更新が届いていたら、更新の方を残す', () {
    fakeAsync((async) {
      final harness = Harness();
      final pending = harness.provider.pendingPosition = Completer<GeoPoint?>();
      harness.start(async);
      harness.provider.controller.add(const GeoPoint(36.0, 140.0));
      pending.complete(const GeoPoint(35.1, 139.1));
      async.flushMicrotasks();

      expect(harness.monitor.location.value, const GeoPoint(36.0, 140.0));
    });
  });

  test('一定間隔で、最新の現在地を backend に送る', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);

      harness.moveAndWait(async, latitude: 35.1, longitude: 139.1);
      harness.moveAndWait(async, latitude: 35.2, longitude: 139.2);

      expect(harness.repository.postedPoints, [
        const GeoPoint(35.1, 139.1),
        const GeoPoint(35.2, 139.2),
      ]);
      expect(harness.monitor.location.value, const GeoPoint(35.2, 139.2));
    });
  });

  test('受け取った結果を、results に流す', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.repository.results.add(resultOf(['a']));

      harness.moveAndWait(async);

      expect(harness.receivedResults.single.friends.single.userId, 'a');
    });
  });

  test('新しく近くに来たフレンドだけ通知する', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.repository.results
        ..add(resultOf(['a'])) // 1 回目: a が来た
        ..add(resultOf(['a'])) // 2 回目: 変化なし
        ..add(resultOf(['a', 'b'])); // 3 回目: b が来た

      harness.moveAndWait(async);
      harness.moveAndWait(async);
      harness.moveAndWait(async);

      expect(harness.notifications.notified.map((friend) => friend.userId), [
        'a',
        'b',
      ]);
    });
  });

  test('通知設定がオフなら、通知しないが、結果は流す', () {
    fakeAsync((async) {
      final harness = Harness()
        ..notificationEnabled = false
        ..start(async);
      harness.repository.results.add(resultOf(['a']));

      harness.moveAndWait(async);

      expect(harness.notifications.notified, isEmpty);
      expect(harness.receivedResults, hasLength(1));
    });
  });

  test('通信に失敗しても監視は続き、次の間隔で回復する', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.repository.shouldFail = true;
      harness.moveAndWait(async);
      expect(harness.receivedResults, isEmpty);

      harness.repository.shouldFail = false;
      harness.repository.results.add(resultOf(['a']));
      async.elapse(interval);

      expect(harness.monitor.isMonitoring, isTrue);
      expect(harness.receivedResults, hasLength(1));
    });
  });

  test('停止すると、送信をやめて、現在地を消す', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.moveAndWait(async);
      final countBeforeStop = harness.repository.postedPoints.length;

      harness.monitor.stop();
      async.elapse(interval * 3);

      expect(harness.monitor.isMonitoring, isFalse);
      expect(harness.repository.postedPoints.length, countBeforeStop);
      expect(harness.monitor.location.value, isNull);
    });
  });

  test('停止すると前回の記録も消すので、再開後の初回は全員を新しく来たものとして通知する', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.repository.results.add(resultOf(['a']));
      harness.moveAndWait(async);
      expect(harness.notifications.notified, hasLength(1));

      harness.monitor.stop();
      harness.monitor.start();
      async.flushMicrotasks();
      harness.moveAndWait(async);

      expect(harness.notifications.notified, hasLength(2));
    });
  });

  test('すでに開始していれば、start を重ねて呼んでも二重にならない', () {
    fakeAsync((async) {
      final harness = Harness()..start(async);
      harness.monitor.start();
      async.flushMicrotasks();

      harness.moveAndWait(async);

      expect(harness.repository.postedPoints, hasLength(1));
    });
  });
}
