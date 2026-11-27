import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/service/auth_gateway.dart';
import 'package:meecha/views/login_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

void main() {
  late FakeAuthGateway gateway;
  late FakeUserRepository userRepository;
  late SessionController session;

  setUp(() {
    gateway = FakeAuthGateway();
    userRepository = FakeUserRepository()
      ..me = const AppUser(userId: 'u1', username: 'alice');
    session = SessionController(
      gateway: gateway,
      tokenProvider: FakeAccessTokenProvider(),
      userRepository: userRepository,
    );
  });

  Future<void> pumpLogin(WidgetTester tester) {
    return pumpScreen(
      tester,
      const LoginView(),
      providers: [
        ChangeNotifierProvider<SessionController>.value(value: session),
      ],
    );
  }

  testWidgets('メールアドレスとパスワードの入力欄、ログインボタンが表示される', (tester) async {
    await pumpLogin(tester);

    expect(find.text('メールアドレス'), findsOneWidget);
    expect(find.text('パスワード'), findsOneWidget);
    expect(find.text('ログイン'), findsOneWidget);
    expect(find.text('パスワードを忘れた方はこちら'), findsOneWidget);
  });

  testWidgets('パスワードは伏せ字で入力される', (tester) async {
    await pumpLogin(tester);

    final passwordField = tester.widget<TextField>(
      find.byKey(const Key('login_password')),
    );
    final emailField = tester.widget<TextField>(
      find.byKey(const Key('login_email')),
    );

    expect(passwordField.obscureText, isTrue);
    expect(emailField.obscureText, isFalse);
  });

  testWidgets('入力してログインを押すと、メールアドレスとパスワードでログインする', (tester) async {
    await pumpLogin(tester);

    await enterTextByKey(tester, 'login_email', ' alice@example.com ');
    await enterTextByKey(tester, 'login_password', 'secret');
    await tapByKey(tester, 'login_button');

    expect(gateway.calls, ['signInWithEmail:alice@example.com']);
    expect(session.status, SessionStatus.loggedIn);
  });

  testWidgets('Google のボタンを押すと、Google ログインをする', (tester) async {
    await pumpLogin(tester);

    await tapByKey(tester, 'google_sign_in_button');

    expect(gateway.calls, ['signInWithGoogle']);
  });

  testWidgets('新規登録を押すと、メールアドレスとパスワードで新規登録する', (tester) async {
    await pumpLogin(tester);

    await enterTextByKey(tester, 'login_email', 'new@example.com');
    await enterTextByKey(tester, 'login_password', 'secret');
    await tapByKey(tester, 'sign_up_button');

    expect(gateway.calls, ['signUpWithEmail:new@example.com']);
  });

  testWidgets('ログインに失敗したら、エラーメッセージを表示する', (tester) async {
    gateway.errorToThrow = const AuthException('メールアドレスまたはパスワードが違います');
    await pumpLogin(tester);

    await enterTextByKey(tester, 'login_email', 'alice@example.com');
    await enterTextByKey(tester, 'login_password', 'wrong');
    await tapByKey(tester, 'login_button');

    expect(find.text('メールアドレスまたはパスワードが違います'), findsOneWidget);
    expect(session.status, isNot(SessionStatus.loggedIn));
  });

  testWidgets('「パスワードを忘れた方」を押すと、入力したメールアドレス宛に再設定メールを送る', (tester) async {
    await pumpLogin(tester);

    await enterTextByKey(tester, 'login_email', 'alice@example.com');
    await tester.tap(find.text('パスワードを忘れた方はこちら'));
    await tester.pumpAndSettle();

    expect(gateway.calls, ['sendPasswordReset:alice@example.com']);
    expect(find.text('パスワード再設定のメールを送りました'), findsOneWidget);
  });

  testWidgets('メールアドレスが空のまま「パスワードを忘れた方」を押すと、入力を促す', (tester) async {
    await pumpLogin(tester);

    await tester.tap(find.text('パスワードを忘れた方はこちら'));
    await tester.pumpAndSettle();

    expect(gateway.calls, isEmpty);
    expect(find.text('メールアドレスを入力してください'), findsOneWidget);
  });
}
