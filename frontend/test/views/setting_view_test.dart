import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/controller/setting_controller.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/views/setting_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

void main() {
  late FakeAuthGateway gateway;
  late FakeSettingRepository settingRepository;
  late FakePreferenceStore preferences;
  late SessionController session;

  setUp(() {
    gateway = FakeAuthGateway(signedIn: true);
    settingRepository = FakeSettingRepository()..radius = 500;
    preferences = FakePreferenceStore();
    session = SessionController(
      gateway: gateway,
      tokenProvider: FakeAccessTokenProvider(),
      userRepository: FakeUserRepository()
        ..me = const AppUser(userId: 'u1', username: 'alice'),
    );
  });

  Future<void> pumpSettings(WidgetTester tester) async {
    await session.initialize();
    await pumpScreen(
      tester,
      const SettingView(),
      providers: [
        ChangeNotifierProvider<SessionController>.value(value: session),
        ChangeNotifierProvider<SettingController>(
          create: (context) => SettingController(
            repository: settingRepository,
            preferences: preferences,
          ),
        ),
      ],
    );
    await tester.pumpAndSettle();
  }

  testWidgets('ユーザー名と、設定項目が表示される', (tester) async {
    await pumpSettings(tester);

    expect(find.text('alice'), findsWidgets); // 名前の欄（とアイコンの頭文字）
    for (final label in [
      'プライベート範囲',
      '通知する距離（半径）',
      'プロフィール設定',
      'メールアドレス変更',
      'パスワード変更',
      '通知設定',
      'ログアウト',
    ]) {
      expect(find.text(label), findsOneWidget, reason: label);
    }
  });

  testWidgets('backend の通知距離が表示される', (tester) async {
    await pumpSettings(tester);

    expect(find.text('500m'), findsOneWidget);
  });

  group('通知する距離', () {
    testWidgets('項目を押すとダイアログが開き、戻ると何も変えずに閉じる', (tester) async {
      await pumpSettings(tester);

      await tester.tap(find.text('通知する距離（半径）'));
      await tester.pumpAndSettle();
      expect(find.text('範囲(半径m)を設定'), findsOneWidget);

      await tester.tap(find.text('戻る'));
      await tester.pumpAndSettle();

      expect(find.text('範囲(半径m)を設定'), findsNothing);
      expect(settingRepository.radius, 500);
    });

    testWidgets('ホイールで選んで決定すると、通知距離を更新してダイアログを閉じる', (tester) async {
      await pumpSettings(tester);
      await tester.tap(find.text('通知する距離（半径）'));
      await tester.pumpAndSettle();

      // 現在の 500 から、ホイールを 1 つ進めて 1000 にする。
      await tester.drag(find.byType(ListWheelScrollView), const Offset(0, -36));
      await tester.pumpAndSettle();
      await tester.tap(find.text('決定'));
      await tester.pumpAndSettle();

      expect(settingRepository.radius, 1000);
      expect(find.text('範囲(半径m)を設定'), findsNothing);
      expect(find.text('1000m'), findsOneWidget);
    });
  });

  testWidgets('通知設定のスイッチを切り替えると、端末に保存される', (tester) async {
    await pumpSettings(tester);

    await tester.tap(find.text('通知設定'));
    await tester.pumpAndSettle();

    expect(
      preferences.values[SettingController.notificationsEnabledKey],
      isFalse,
    );
  });

  testWidgets('ログアウトを押すと、ログアウトする', (tester) async {
    await pumpSettings(tester);

    await tapByKey(tester, 'logout_button');

    expect(gateway.calls, contains('signOut'));
    expect(session.status, SessionStatus.loggedOut);
  });
}
