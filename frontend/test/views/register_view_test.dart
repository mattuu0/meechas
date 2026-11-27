import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/views/register_view.dart';
import 'package:provider/provider.dart';

import '../fakes.dart';
import '../widget_helpers.dart';

void main() {
  late FakeAuthGateway gateway;
  late FakeUserRepository userRepository;
  late SessionController session;

  setUp(() {
    gateway = FakeAuthGateway(signedIn: true);
    userRepository = FakeUserRepository();
    session = SessionController(
      gateway: gateway,
      tokenProvider: FakeAccessTokenProvider(),
      userRepository: userRepository,
    );
  });

  Future<void> pumpRegister(WidgetTester tester) async {
    await session.initialize();
    await pumpScreen(
      tester,
      const RegisterView(),
      providers: [
        ChangeNotifierProvider<SessionController>.value(value: session),
      ],
    );
  }

  testWidgets('ユーザー名を入力して登録すると、ログイン完了になる', (tester) async {
    await pumpRegister(tester);

    await enterTextByKey(tester, 'register_username', 'alice');
    await tapByKey(tester, 'register_button');

    expect(userRepository.registeredUsernames, ['alice']);
    expect(session.status, SessionStatus.loggedIn);
  });

  testWidgets('登録に失敗したら、エラーメッセージを表示する', (tester) async {
    await pumpRegister(tester);
    userRepository.errorToThrow = const ApiException(
      'そのユーザー名は使われています',
      statusCode: 409,
    );

    await enterTextByKey(tester, 'register_username', 'alice');
    await tapByKey(tester, 'register_button');

    expect(find.text('そのユーザー名は使われています'), findsOneWidget);
    expect(session.status, SessionStatus.needsProfile);
  });

  testWidgets('「別のアカウントでログイン」を押すと、ログアウトする', (tester) async {
    await pumpRegister(tester);

    await tapByKey(tester, 'register_sign_out');

    expect(gateway.calls, contains('signOut'));
    expect(session.status, SessionStatus.loggedOut);
  });
}
