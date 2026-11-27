import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/session_controller.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/service/auth_gateway.dart';

import '../fakes.dart';

void main() {
  late FakeAuthGateway gateway;
  late FakeAccessTokenProvider tokenProvider;
  late FakeUserRepository userRepository;
  late int signedInCount;
  late int signedOutCount;

  SessionController createController() {
    return SessionController(
      gateway: gateway,
      tokenProvider: tokenProvider,
      userRepository: userRepository,
      onSignedIn: () => signedInCount++,
      onSignedOut: () => signedOutCount++,
    );
  }

  setUp(() {
    gateway = FakeAuthGateway();
    tokenProvider = FakeAccessTokenProvider();
    userRepository = FakeUserRepository();
    signedInCount = 0;
    signedOutCount = 0;
  });

  group('initialize', () {
    test('最初は読み込み中', () {
      expect(createController().status, SessionStatus.loading);
    });

    test('ログインしていなければ、ログイン画面の状態になる', () async {
      final controller = createController();

      await controller.initialize();

      expect(controller.status, SessionStatus.loggedOut);
    });

    test('ログイン済みでプロフィールもあれば、ログイン完了の状態になる', () async {
      gateway.signedIn = true;
      userRepository.me = const AppUser(userId: 'u1', username: 'alice');
      final controller = createController();

      await controller.initialize();

      expect(controller.status, SessionStatus.loggedIn);
      expect(controller.user!.username, 'alice');
      expect(signedInCount, 1);
    });

    test('ログイン済みでもプロフィールが未登録なら、登録が必要な状態になる', () async {
      gateway.signedIn = true;
      final controller = createController();

      await controller.initialize();

      expect(controller.status, SessionStatus.needsProfile);
      expect(signedInCount, 0);
    });

    test('通信に失敗したら、エラーの状態になる', () async {
      gateway.signedIn = true;
      userRepository.errorToThrow = const ApiException('サーバーに接続できませんでした');
      final controller = createController();

      await controller.initialize();

      expect(controller.status, SessionStatus.error);
      expect(controller.errorMessage, contains('接続'));
    });

    test('認証が無効（401）なら、ログアウトしてログイン画面の状態になる', () async {
      gateway.signedIn = true;
      userRepository.errorToThrow = const ApiException(
        'トークンが無効です',
        statusCode: 401,
      );
      final controller = createController();

      await controller.initialize();

      expect(controller.status, SessionStatus.loggedOut);
      expect(gateway.calls, contains('signOut'));
      expect(tokenProvider.clearCount, 1);
    });

    test('エラーの状態から、もう一度 initialize で回復できる', () async {
      gateway.signedIn = true;
      userRepository.errorToThrow = const ApiException('接続できません');
      final controller = createController();
      await controller.initialize();

      userRepository
        ..errorToThrow = null
        ..me = const AppUser(userId: 'u1', username: 'alice');
      await controller.initialize();

      expect(controller.status, SessionStatus.loggedIn);
    });
  });

  group('ログイン', () {
    test('メールアドレスでログインすると、プロフィールを読み込んでログイン完了になる', () async {
      userRepository.me = const AppUser(userId: 'u1', username: 'alice');
      final controller = createController();
      await controller.initialize();

      await controller.signInWithEmail('alice@example.com', 'secret');

      expect(gateway.calls, ['signInWithEmail:alice@example.com']);
      expect(controller.status, SessionStatus.loggedIn);
      expect(controller.isBusy, isFalse);
      expect(signedInCount, 1);
    });

    test('新規登録と Google ログインも、それぞれの操作を呼ぶ', () async {
      userRepository.me = const AppUser(userId: 'u1', username: 'alice');
      final controller = createController();

      await controller.signUpWithEmail('new@example.com', 'secret');
      await controller.signInWithGoogle();

      expect(gateway.calls, [
        'signUpWithEmail:new@example.com',
        'signInWithGoogle',
      ]);
    });

    test('初めてのログインなら、ユーザー名の登録が必要な状態になる', () async {
      final controller = createController();

      await controller.signInWithEmail('alice@example.com', 'secret');

      expect(controller.status, SessionStatus.needsProfile);
    });

    test('ログインに失敗したら、エラーメッセージを持ち、ログイン画面のままになる', () async {
      gateway.errorToThrow = const AuthException('メールアドレスまたはパスワードが違います');
      final controller = createController();
      await controller.initialize();

      await controller.signInWithEmail('alice@example.com', 'wrong');

      expect(controller.status, SessionStatus.loggedOut);
      expect(controller.errorMessage, 'メールアドレスまたはパスワードが違います');
      expect(controller.isBusy, isFalse);
    });

    test('利用者がキャンセルしたときは、エラーを表示しない', () async {
      gateway.errorToThrow = const AuthException(
        'キャンセルしました',
        isCancelled: true,
      );
      final controller = createController();
      await controller.initialize();

      await controller.signInWithGoogle();

      expect(controller.errorMessage, isNull);
    });

    test('次の操作を始めると、前のエラーは消える', () async {
      gateway.errorToThrow = const AuthException('失敗');
      final controller = createController();
      await controller.signInWithEmail('a', 'b');
      expect(controller.errorMessage, isNotNull);

      gateway.errorToThrow = null;
      await controller.signInWithEmail('a', 'b');

      expect(controller.errorMessage, isNull);
    });
  });

  group('パスワード再設定', () {
    test('メールを送れたら、お知らせを持つ', () async {
      final controller = createController();

      await controller.sendPasswordReset(' alice@example.com ');

      expect(gateway.calls, ['sendPasswordReset:alice@example.com']);
      expect(controller.noticeMessage, isNotNull);
      expect(controller.errorMessage, isNull);
    });

    test('メールアドレスが空なら、送らずにエラーにする', () async {
      final controller = createController();

      await controller.sendPasswordReset('  ');

      expect(gateway.calls, isEmpty);
      expect(controller.errorMessage, isNotNull);
    });

    test('送れなかったら、エラーメッセージを持つ', () async {
      gateway.errorToThrow = const AuthException('メールアドレスの形式が正しくありません');
      final controller = createController();

      await controller.sendPasswordReset('bad');

      expect(controller.errorMessage, 'メールアドレスの形式が正しくありません');
    });
  });

  group('プロフィール登録', () {
    test('ユーザー名を登録すると、ログイン完了になる', () async {
      gateway.signedIn = true;
      final controller = createController();
      await controller.initialize();

      await controller.registerProfile(' alice ');

      expect(userRepository.registeredUsernames, ['alice']);
      expect(controller.status, SessionStatus.loggedIn);
      expect(controller.user!.username, 'alice');
      expect(signedInCount, 1);
    });

    test('登録に失敗したら、エラーメッセージを持ち、登録画面のままになる', () async {
      gateway.signedIn = true;
      final controller = createController();
      await controller.initialize();
      userRepository.errorToThrow = const ApiException(
        'そのユーザー名は使われています',
        statusCode: 409,
      );

      await controller.registerProfile('alice');

      expect(controller.status, SessionStatus.needsProfile);
      expect(controller.errorMessage, 'そのユーザー名は使われています');
      expect(controller.isBusy, isFalse);
    });
  });

  group('ログアウト', () {
    test('認証基盤からログアウトし、トークンを捨て、ログイン画面の状態になる', () async {
      gateway.signedIn = true;
      userRepository.me = const AppUser(userId: 'u1', username: 'alice');
      final controller = createController();
      await controller.initialize();

      await controller.signOut();

      expect(controller.status, SessionStatus.loggedOut);
      expect(controller.user, isNull);
      expect(gateway.calls, contains('signOut'));
      expect(tokenProvider.clearCount, 1);
      expect(signedOutCount, 1);
    });
  });
}
