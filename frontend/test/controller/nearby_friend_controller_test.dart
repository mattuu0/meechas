import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/nearby_friend_controller.dart';
import 'package:meecha/service/heading_provider.dart';
import 'package:meecha/service/location_monitor.dart';

import '../fakes.dart';

/// 方角を自由に流せる偽物。
class FakeHeadingProvider implements HeadingProvider {
  final StreamController<double?> controller =
      StreamController<double?>.broadcast();

  @override
  Stream<double?> headings() => controller.stream;
}

void main() {
  late FakeHeadingProvider headingProvider;
  late LocationMonitor monitor;
  late NearbyFriendController controller;

  setUp(() {
    headingProvider = FakeHeadingProvider();
    monitor = LocationMonitor(
      provider: FakeLocationProvider(),
      repository: FakeLocationRepository(),
      notificationService: FakeNotificationService(),
      interval: const Duration(seconds: 3),
    );
    controller = NearbyFriendController(
      monitor,
      headingProvider: headingProvider,
    );
  });

  tearDown(() async {
    controller.dispose();
    await monitor.dispose();
    await headingProvider.controller.close();
  });

  Future<void> emit(double? degrees) async {
    headingProvider.controller.add(degrees);
    await Future<void>.delayed(Duration.zero);
  }

  test('方角が届くと、heading に反映される', () async {
    expect(controller.heading.value, isNull);

    await emit(90);

    expect(controller.heading.value, 90);
  });

  test('小さな揺れ（3 度未満）は、無視する', () async {
    await emit(90);
    await emit(91.5);

    expect(controller.heading.value, 90);
  });

  test('3 度以上動いたら、更新する', () async {
    await emit(90);
    await emit(95);

    expect(controller.heading.value, 95);
  });

  test('0 度をまたぐ小さな変化（359 → 1）も、揺れとして無視する', () async {
    await emit(359);
    await emit(1);

    expect(controller.heading.value, 359);
  });

  test('方角が取れなくなったら null に戻す', () async {
    await emit(90);
    await emit(null);

    expect(controller.heading.value, isNull);
  });
}
