import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/service/auth_gateway.dart';
import 'package:meecha/service/dev_auth_gateway.dart';

import '../fakes.dart';

void main() {
  late FakeSecureStore store;
  late DevAuthGateway gateway;

  setUp(() {
    store = FakeSecureStore();
    gateway = DevAuthGateway(store);
  });

  test('最初はログインしていない', () async {
    expect(await gateway.isSignedIn(), isFalse);
    expect(await gateway.loadCredential(), isNull);
  });

  test('メールアドレスでログインすると、その文字列が認証情報になる', () async {
    await gateway.signInWithEmail('  alice@example.com ', 'ignored');

    expect(await gateway.isSignedIn(), isTrue);
    expect(await gateway.loadCredential(), 'alice@example.com');
    expect(gateway.providerName, 'dev');
  });

  test('メールアドレスが空ならログインできない', () async {
    await expectLater(
      gateway.signInWithEmail('  ', 'x'),
      throwsA(isA<AuthException>()),
    );
    expect(await gateway.isSignedIn(), isFalse);
  });

  test('Google ボタンは、固定の開発用ユーザーでログインする', () async {
    await gateway.signInWithGoogle();

    expect(await gateway.loadCredential(), DevAuthGateway.googleDevIdentity);
  });

  test('ログアウトすると認証情報を消す', () async {
    await gateway.signInWithEmail('alice', 'x');

    await gateway.signOut();

    expect(await gateway.isSignedIn(), isFalse);
  });

  test('パスワード再設定は開発モードでは使えない', () async {
    await expectLater(
      gateway.sendPasswordReset('alice'),
      throwsA(isA<AuthException>()),
    );
  });
}
