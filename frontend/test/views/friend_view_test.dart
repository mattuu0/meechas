import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/components/app_buttons.dart';
import 'package:meecha/controller/friend_controller.dart';
import 'package:meecha/controller/nearby_friend_controller.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/service/location_monitor.dart';
import 'package:meecha/service/location_provider.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/model/friend.dart';
import 'package:meecha/model/pending_request.dart';
import 'package:meecha/views/friend_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

Friend friendOf(String userId, String username) {
  return Friend(
    userId: userId,
    username: username,
    since: DateTime.utc(2026, 11, 27),
  );
}

PendingRequest requestOf(String userId, String username) {
  return PendingRequest(
    userId: userId,
    username: username,
    requestedAt: DateTime.utc(2026, 11, 27),
  );
}

void main() {
  late FakeFriendRepository repository;
  late FakeLocationProvider locationProvider;
  late FakeLocationRepository locationRepository;
  late LocationMonitor monitor;
  late NearbyFriendController nearbyController;

  setUp(() {
    locationProvider = FakeLocationProvider();
    locationRepository = FakeLocationRepository();
    monitor = LocationMonitor(
      provider: locationProvider,
      repository: locationRepository,
      notificationService: FakeNotificationService(),
      interval: const Duration(seconds: 3),
    );
    nearbyController = NearbyFriendController(monitor);
    repository = FakeFriendRepository()
      ..friends = [friendOf('f1', 'alice'), friendOf('f2', 'bob')]
      ..received = [requestOf('r1', 'carol')]
      ..sent = [requestOf('s1', 'dave')];
  });

  tearDown(() async {
    nearbyController.dispose();
    await monitor.dispose();
  });

  Future<void> pumpFriendView(WidgetTester tester) async {
    await pumpScreen(
      tester,
      const FriendView(),
      providers: [
        ChangeNotifierProvider<FriendController>(
          create: (context) => FriendController(repository),
        ),
        ChangeNotifierProvider<NearbyFriendController>.value(
          value: nearbyController,
        ),
      ],
    );
    await tester.pumpAndSettle();
  }

  testWidgets('画面を開くと、フレンドの一覧が表示される', (tester) async {
    await pumpFriendView(tester);

    expect(find.text('フレンド'), findsOneWidget); // タブ
    expect(find.text('alice'), findsOneWidget);
    expect(find.text('bob'), findsOneWidget);
    expect(find.text('近くにいません'), findsNWidgets(2));
  });

  testWidgets('近くにいるフレンドには、距離を表示する', (tester) async {
    locationRepository.results.add(
      const LocationResult(
        shared: true,
        friends: [
          NearbyFriend(
            userId: 'f1',
            username: 'alice',
            distanceMeters: 120,
            latitude: 35.0,
            longitude: 139.0,
          ),
        ],
      ),
    );
    await pumpFriendView(tester);
    await monitor.start();
    locationProvider.controller.add(const GeoPoint(35.0, 139.0));
    // 位置の送信は一定間隔のタイマーで行われる。テストの時計を進めて、送信させる。
    await tester.pump(const Duration(seconds: 3));
    await tester.pump();

    expect(find.text('約120m 先にいます'), findsOneWidget);
    expect(find.text('近くにいません'), findsOneWidget);

    // 位置の送信タイマーを止めておく（残っていると後片付けで検出される）。
    unawaited(monitor.stop());
  });

  testWidgets('フレンドがいなければ、案内の文字を表示する', (tester) async {
    repository.friends = [];
    await pumpFriendView(tester);

    expect(find.text('フレンドはまだいません'), findsOneWidget);
  });

  testWidgets('フレンドの×を押すと、削除して一覧を読み直す', (tester) async {
    await pumpFriendView(tester);

    await tester.tap(find.byType(NoButton).first);
    await tester.pumpAndSettle();

    expect(repository.calls, contains('delete:f1'));
    expect(
      repository.calls.where((call) => call == 'list').length,
      greaterThanOrEqualTo(2),
    );
  });

  testWidgets('操作が失敗したら、エラーメッセージを表示する', (tester) async {
    await pumpFriendView(tester);
    repository.errorToThrow = const ApiException(
      'フレンドではありません',
      statusCode: 404,
    );

    await tester.tap(find.byType(NoButton).first);
    await tester.pumpAndSettle();

    expect(find.text('フレンドではありません'), findsWidgets);
  });

  testWidgets('「承認前」のタブには、届いた申請が表示され、✓で承認できる', (tester) async {
    await pumpFriendView(tester);

    await tester.tap(find.text('承認前'));
    await tester.pumpAndSettle();
    expect(find.text('carol'), findsOneWidget);
    expect(find.text('alice'), findsNothing);

    await tester.tap(find.byType(YesButton));
    await tester.pumpAndSettle();

    expect(repository.calls, contains('accept:r1'));
  });

  testWidgets('「承認前」の×を押すと、申請を拒否する', (tester) async {
    await pumpFriendView(tester);
    await tester.tap(find.text('承認前'));
    await tester.pumpAndSettle();

    await tester.tap(find.byType(NoButton));
    await tester.pumpAndSettle();

    expect(repository.calls, contains('reject:r1'));
  });

  testWidgets('「申請中」のタブには、送った申請が表示され、×で取り消せる', (tester) async {
    await pumpFriendView(tester);

    await tester.tap(find.text('申請中'));
    await tester.pumpAndSettle();
    expect(find.text('dave'), findsOneWidget);

    await tester.tap(find.byType(NoButton));
    await tester.pumpAndSettle();

    expect(repository.calls, contains('cancel:s1'));
  });

  group('ユーザー検索', () {
    Future<void> openSearchSheet(WidgetTester tester) async {
      await pumpFriendView(tester);
      await tapByKey(tester, 'friend_search_button');
    }

    testWidgets('検索ボタンを押すと、検索のシートが開く', (tester) async {
      await openSearchSheet(tester);

      expect(find.text('ユーザー検索'), findsOneWidget);
      expect(find.byKey(const Key('search_field')), findsOneWidget);
    });

    testWidgets('入力が空のあいだは、検索ボタンを押しても検索されない', (tester) async {
      await openSearchSheet(tester);

      await tester.tap(find.byKey(const Key('search_button')));
      await tester.pumpAndSettle();

      expect(
        repository.calls.where((call) => call.startsWith('search')),
        isEmpty,
      );
    });

    testWidgets('入力して検索すると、結果が表示され、申請を送れる', (tester) async {
      repository.searchResults = [
        const AppUser(userId: 'u1', username: 'alice_2'),
      ];
      await openSearchSheet(tester);

      await enterTextByKey(tester, 'search_field', 'ali');
      await tapByKey(tester, 'search_button');

      expect(repository.calls, contains('search:ali'));
      expect(find.text('alice_2'), findsOneWidget);

      await tester.tap(find.text('申請'));
      await tester.pumpAndSettle();

      expect(repository.calls, contains('send:u1'));
      expect(find.text('申請済み'), findsOneWidget);
    });

    testWidgets('該当するユーザーがいなければ、その旨を表示する', (tester) async {
      repository.searchResults = [];
      await openSearchSheet(tester);

      await enterTextByKey(tester, 'search_field', 'nobody');
      await tapByKey(tester, 'search_button');

      expect(find.text('該当するユーザーが見つかりません'), findsOneWidget);
    });

    testWidgets('申請に失敗したら、エラーメッセージを表示し、申請済みにしない', (tester) async {
      repository.searchResults = [
        const AppUser(userId: 'u1', username: 'alice_2'),
      ];
      await openSearchSheet(tester);
      await enterTextByKey(tester, 'search_field', 'ali');
      await tapByKey(tester, 'search_button');
      repository.errorToThrow = const ApiException(
        'すでにフレンド申請中、またはフレンドです',
        statusCode: 409,
      );

      await tester.tap(find.text('申請'));
      await tester.pumpAndSettle();

      expect(find.text('すでにフレンド申請中、またはフレンドです'), findsOneWidget);
      expect(find.text('申請済み'), findsNothing);
    });
  });
}
