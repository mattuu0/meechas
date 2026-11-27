import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/app.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/views/error_view.dart';
import 'package:meecha/views/loading_view.dart';
import 'package:meecha/views/login_view.dart';
import 'package:meecha/views/register_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

void main() {
  late FakeAuthGateway gateway;
  late FakeUserRepository userRepository;
  late SessionController session;

  setUp(() {
    gateway = FakeAuthGateway();
    userRepository = FakeUserRepository();
    session = SessionController(
      gateway: gateway,
      tokenProvider: FakeAccessTokenProvider(),
      userRepository: userRepository,
    );
  });

  Future<void> pumpRoot(WidgetTester tester) {
    return pumpScreen(
      tester,
      const AppRoot(),
      providers: [
        ChangeNotifierProvider<SessionController>.value(value: session),
      ],
    );
  }

  testWidgets('読み込み中は、読み込み画面を表示する', (tester) async {
    await pumpRoot(tester);

    expect(find.byType(LoadingView), findsOneWidget);
    expect(find.text('読み込み中...'), findsOneWidget);
  });

  testWidgets('ログインしていなければ、ログイン画面を表示する', (tester) async {
    await session.initialize();
    await pumpRoot(tester);

    expect(find.byType(LoginView), findsOneWidget);
  });

  testWidgets('プロフィール未登録なら、ユーザー名の登録画面を表示する', (tester) async {
    gateway.signedIn = true;
    await session.initialize();
    await pumpRoot(tester);

    expect(find.byType(RegisterView), findsOneWidget);
  });

  testWidgets('エラーなら、エラー画面を表示し、再読み込みで回復できる', (tester) async {
    gateway.signedIn = true;
    userRepository.errorToThrow = const ApiException('サーバーに接続できませんでした');
    await session.initialize();
    await pumpRoot(tester);

    expect(find.byType(ErrorView), findsOneWidget);
    expect(find.text('エラーが発生しました'), findsOneWidget);
    expect(find.text('サーバーに接続できませんでした'), findsOneWidget);

    // 接続が回復した状態で「再読み込み」を押す。
    userRepository.errorToThrow = null;
    await tester.tap(find.text('再読み込み'));
    await tester.pumpAndSettle();

    expect(find.byType(RegisterView), findsOneWidget);
  });

  testWidgets('状態が変わると、表示する画面も切り替わる', (tester) async {
    await session.initialize();
    await pumpRoot(tester);
    expect(find.byType(LoginView), findsOneWidget);

    // ログイン → プロフィール未登録の画面へ。
    await session.signInWithEmail('alice@example.com', 'secret');
    await tester.pumpAndSettle();

    expect(find.byType(RegisterView), findsOneWidget);
  });
}
