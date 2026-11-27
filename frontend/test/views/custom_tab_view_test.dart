import 'dart:async';

import 'package:flutter/widgets.dart';

import 'package:flutter_map/flutter_map.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/components/friend_map_pin.dart';
import 'package:meecha/controller/friend_controller.dart';
import 'package:meecha/controller/nearby_friend_controller.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/controller/setting_controller.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/service/location_monitor.dart';
import 'package:meecha/service/location_provider.dart';
import 'package:meecha/views/custom_tab_view.dart';
import 'package:meecha/views/friend_view.dart';
import 'package:meecha/views/map_view.dart';
import 'package:meecha/views/setting_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

void main() {
  late FakeLocationProvider locationProvider;
  late FakeLocationRepository locationRepository;
  late LocationMonitor monitor;
  late NearbyFriendController nearbyController;

  setUp(() async {
    locationProvider = FakeLocationProvider();
    locationRepository = FakeLocationRepository();
    monitor = LocationMonitor(
      provider: locationProvider,
      repository: locationRepository,
      notificationService: FakeNotificationService(),
      interval: const Duration(seconds: 3),
    );
    nearbyController = NearbyFriendController(monitor);
  });

  tearDown(() async {
    nearbyController.dispose();
    await monitor.dispose();
  });

  Future<void> pumpTabs(WidgetTester tester) async {
    final session = SessionController(
      gateway: FakeAuthGateway(signedIn: true),
      tokenProvider: FakeAccessTokenProvider(),
      userRepository: FakeUserRepository()
        ..me = const AppUser(userId: 'u1', username: 'alice'),
    );
    await session.initialize();

    await pumpScreen(
      tester,
      const CustomTabView(),
      providers: [
        ChangeNotifierProvider<SessionController>.value(value: session),
        ChangeNotifierProvider<FriendController>(
          create: (context) => FriendController(FakeFriendRepository()),
        ),
        ChangeNotifierProvider<SettingController>(
          create: (context) => SettingController(
            repository: FakeSettingRepository(),
            preferences: FakePreferenceStore(),
          ),
        ),
        ChangeNotifierProvider<NearbyFriendController>.value(
          value: nearbyController,
        ),
      ],
    );
  }

  testWidgets('最初はマップのタブが表示される', (tester) async {
    await pumpTabs(tester);

    expect(find.byType(MapView), findsOneWidget);
    expect(find.byType(FlutterMap), findsOneWidget);
    expect(find.byType(FriendView), findsNothing);
  });

  testWidgets('タブを押すと、フレンド・設定の画面に切り替わり、またマップに戻れる', (tester) async {
    await pumpTabs(tester);

    await tester.tap(find.byKey(const Key('tab_0')));
    await tester.pumpAndSettle();
    expect(find.byType(FriendView), findsOneWidget);
    expect(find.byType(MapView), findsNothing);

    await tester.tap(find.byKey(const Key('tab_2')));
    await tester.pumpAndSettle();
    expect(find.byType(SettingView), findsOneWidget);

    await tester.tap(find.byKey(const Key('tab_1')));
    await tester.pumpAndSettle();
    expect(find.byType(MapView), findsOneWidget);
  });

  testWidgets('近くのフレンドの結果を受け取ると、地図にフレンドのピンが表示される', (tester) async {
    await pumpTabs(tester);
    expect(find.byType(FriendMapPin), findsNothing);

    // backend から、近くのフレンドが 1 人いる結果が届いた状況を再現する。
    locationRepository.results.add(
      LocationResult(
        shared: true,
        friends: [nearbyFriend('f1', username: 'bob')],
      ),
    );
    await monitor.start();
    locationProvider.controller.add(const GeoPoint(35.0, 139.0));
    // 位置の送信は一定間隔のタイマーで行われる。テストの時計を 3 秒進めて、送信させる。
    await tester.pump(const Duration(seconds: 3));
    await tester.pump();

    expect(find.byType(FriendMapPin), findsOneWidget);
    expect(find.text('B'), findsOneWidget); // bob の頭文字

    // 位置の送信タイマーが残っていると、テストの後片付けで検出されるので、止めておく。
    // stop は状態の初期化（タイマーの停止）を同期的に済ませるので、完了を待つ必要はない。
    // （testWidgets の疑似時計の中では、購読のキャンセルの完了を待つと、先に進めなくなる）
    unawaited(monitor.stop());
  });
}
