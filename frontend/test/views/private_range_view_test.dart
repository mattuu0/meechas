import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/nearby_friend_controller.dart';
import 'package:meecha/model/ignore_area.dart';
import 'package:meecha/repository/setting_repository.dart';
import 'package:meecha/service/location_monitor.dart';
import 'package:meecha/service/location_provider.dart';
import 'package:meecha/views/private_range_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

/// 現在地（地図の中心になる場所）。
const GeoPoint userPoint = GeoPoint(35.0, 139.0);


/// 地図をタップ・ドラッグした後に、画面を更新する。
///
/// 地図のタイルは読み込みの途中（テストでは通信が必ず失敗する）で、アニメーションが
/// 終わらないことがあり、pumpAndSettle だと時間切れになる。そのため、決まった時間だけ進める。
Future<void> pumpAfterMapGesture(WidgetTester tester) {
  return tester.pump(const Duration(milliseconds: 600));
}

void main() {
  late FakeLocationProvider locationProvider;
  late LocationMonitor monitor;
  late NearbyFriendController nearbyController;
  late FakeSettingRepository settingRepository;
  late int closeCount;

  setUp(() {
    locationProvider = FakeLocationProvider();
    monitor = LocationMonitor(
      provider: locationProvider,
      repository: FakeLocationRepository(),
      notificationService: FakeNotificationService(),
      interval: const Duration(seconds: 3),
    );
    nearbyController = NearbyFriendController(monitor);
    settingRepository = FakeSettingRepository();
    closeCount = 0;
  });

  tearDown(() async {
    nearbyController.dispose();
    await monitor.dispose();
  });

  Future<void> pumpPrivateRange(WidgetTester tester, {bool hasLocation = true}) async {
    await pumpScreen(
      tester,
      PrivateRangeView(onClose: () => closeCount++),
      providers: [
        Provider<SettingRepository>.value(value: settingRepository),
        ChangeNotifierProvider<NearbyFriendController>.value(value: nearbyController),
      ],
    );

    if (hasLocation) {
      await monitor.start();
      locationProvider.controller.add(userPoint);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 50));
    }
  }

  /// テストの最後に、位置の送信タイマーを止める（残っていると後片付けで検出される）。
  void stopMonitor() => unawaited(monitor.stop());

  testWidgets('現在地を取得できるまでは、読み込み中を表示する', (tester) async {
    await pumpPrivateRange(tester, hasLocation: false);

    expect(find.text('現在地を取得中…'), findsOneWidget);
    expect(find.byKey(const Key('plus_button')), findsNothing);
  });

  testWidgets('現在地を取得すると、地図と＋ボタン、戻るボタンが表示される', (tester) async {
    await pumpPrivateRange(tester);

    expect(find.text('現在地を取得中…'), findsNothing);
    expect(find.byKey(const Key('plus_button')), findsOneWidget);
    expect(find.text('戻る'), findsOneWidget);
    stopMonitor();
  });

  testWidgets('登録済みの範囲が、ピンとして地図に表示される', (tester) async {
    settingRepository.ignoreAreas = const [
      IgnoreArea(name: '自宅', latitude: 35.0, longitude: 139.0, radiusMeters: 500),
    ];

    await pumpPrivateRange(tester);
    await tester.pump();

    expect(find.byKey(const Key('pin_pin-0')), findsOneWidget);
    stopMonitor();
  });

  testWidgets('＋ボタンで範囲を選び、地図をタップしてピンを置き、決定で保存できる', (tester) async {
    await pumpPrivateRange(tester);

    // ＋ボタン → 半径のダイアログ → 決定（初期値は 50m）
    await tapByKey(tester, 'plus_button');
    expect(find.text('範囲(半径m)を選択してください'), findsOneWidget);
    await tester.tap(find.text('決定'));
    await tester.pumpAndSettle();

    // 編集モード: 「戻る」と「決定」が表示され、＋ボタンは消える。
    expect(find.byKey(const Key('plus_button')), findsNothing);
    expect(find.text('戻る'), findsOneWidget);
    expect(find.text('決定'), findsOneWidget);

    // 地図の中央をタップして、ピンを置く。
    await tester.tapAt(tester.getCenter(find.byType(PrivateRangeView)));
    await pumpAfterMapGesture(tester);
    expect(find.byKey(const Key('pin_pin-0')), findsOneWidget);

    // 決定で保存して、通常の表示（＋ボタンあり）に戻る。
    await tester.tap(find.text('決定'));
    await tester.pumpAndSettle();

    final saved = settingRepository.savedIgnoreAreas.single.single;
    expect(saved.radiusMeters, 50);
    expect(saved.latitude, closeTo(userPoint.latitude, 0.01));
    expect(saved.longitude, closeTo(userPoint.longitude, 0.01));
    expect(find.byKey(const Key('plus_button')), findsOneWidget);
    stopMonitor();
  });

  testWidgets('編集中にピンをドラッグすると、位置が動く', (tester) async {
    await pumpPrivateRange(tester);
    await tapByKey(tester, 'plus_button');
    await tester.tap(find.text('決定'));
    await tester.pumpAndSettle();
    await tester.tapAt(tester.getCenter(find.byType(PrivateRangeView)));
    await pumpAfterMapGesture(tester);

    // ピンを右へ 80 ピクセルドラッグする。
    await tester.drag(find.byKey(const Key('pin_pin-0')), const Offset(80, 0));
    await pumpAfterMapGesture(tester);
    await tester.tap(find.text('決定'));
    await tester.pumpAndSettle();

    final saved = settingRepository.savedIgnoreAreas.single.single;
    expect(saved.longitude, greaterThan(userPoint.longitude)); // 東へ動いた
    stopMonitor();
  });

  testWidgets('編集中に戻ると、置いたピンは破棄され、保存もされない', (tester) async {
    await pumpPrivateRange(tester);
    await tapByKey(tester, 'plus_button');
    await tester.tap(find.text('決定'));
    await tester.pumpAndSettle();
    await tester.tapAt(tester.getCenter(find.byType(PrivateRangeView)));
    await pumpAfterMapGesture(tester);
    expect(find.byKey(const Key('pin_pin-0')), findsOneWidget);

    await tester.tap(find.text('戻る'));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('pin_pin-0')), findsNothing);
    expect(settingRepository.savedIgnoreAreas, isEmpty);
    expect(find.byKey(const Key('plus_button')), findsOneWidget);
    stopMonitor();
  });

  testWidgets('ダイアログの背景をタップすると、何も追加せずに閉じる', (tester) async {
    await pumpPrivateRange(tester);
    await tapByKey(tester, 'plus_button');

    await tester.tapAt(const Offset(10, 10)); // ダイアログの外側
    await tester.pumpAndSettle();

    expect(find.text('範囲(半径m)を選択してください'), findsNothing);
    expect(find.byKey(const Key('plus_button')), findsOneWidget);
    stopMonitor();
  });

  testWidgets('既存のピンをタップすると、削除の確認が出て、削除すると保存される', (tester) async {
    settingRepository.ignoreAreas = const [
      IgnoreArea(name: '自宅', latitude: 35.0, longitude: 139.0, radiusMeters: 500),
    ];
    await pumpPrivateRange(tester);
    await tester.pump();

    await tester.tap(find.byKey(const Key('pin_pin-0')));
    await tester.pumpAndSettle();
    expect(find.text('ピンを削除しますか？'), findsOneWidget);

    await tester.tap(find.text('削除'));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('pin_pin-0')), findsNothing);
    expect(settingRepository.savedIgnoreAreas.single, isEmpty);
    stopMonitor();
  });

  testWidgets('削除の確認でキャンセルすると、ピンは残る', (tester) async {
    settingRepository.ignoreAreas = const [
      IgnoreArea(name: '自宅', latitude: 35.0, longitude: 139.0, radiusMeters: 500),
    ];
    await pumpPrivateRange(tester);
    await tester.pump();

    await tester.tap(find.byKey(const Key('pin_pin-0')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('キャンセル'));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('pin_pin-0')), findsOneWidget);
    expect(settingRepository.savedIgnoreAreas, isEmpty);
    stopMonitor();
  });

  testWidgets('通常の表示で戻るを押すと、保存して画面を閉じる', (tester) async {
    await pumpPrivateRange(tester);

    await tester.tap(find.text('戻る'));
    await tester.pumpAndSettle();

    expect(settingRepository.savedIgnoreAreas, hasLength(1));
    expect(closeCount, 1);
    stopMonitor();
  });
}
