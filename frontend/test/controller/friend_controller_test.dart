import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/friend_controller.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/model/friend.dart';
import 'package:meecha/model/pending_request.dart';

import '../fakes.dart';

Friend friendOf(String userId) {
  return Friend(
    userId: userId,
    username: 'name_$userId',
    since: DateTime.utc(2026, 11, 27),
  );
}

PendingRequest requestOf(String userId) {
  return PendingRequest(
    userId: userId,
    username: 'name_$userId',
    requestedAt: DateTime.utc(2026, 11, 27),
  );
}

void main() {
  late FakeFriendRepository repository;
  late FriendController controller;

  setUp(() {
    repository = FakeFriendRepository();
    controller = FriendController(repository);
  });

  group('一覧の読み込み', () {
    test('loadFriends でフレンドの一覧を取得する', () async {
      repository.friends = [friendOf('a'), friendOf('b')];

      await controller.loadFriends();

      expect(controller.friends.map((friend) => friend.userId), ['a', 'b']);
      expect(controller.isLoading, isFalse);
      expect(controller.loadError, isNull);
    });

    test('loadRequests で届いた申請と送った申請を取得する', () async {
      repository
        ..received = [requestOf('a')]
        ..sent = [requestOf('b')];

      await controller.loadRequests();

      expect(controller.received.single.userId, 'a');
      expect(controller.sent.single.userId, 'b');
    });

    test('読み込みに失敗したら、loadError にメッセージを持つ', () async {
      repository.errorToThrow = const ApiException('サーバーに接続できませんでした');

      await controller.loadFriends();

      expect(controller.loadError, contains('接続'));
      expect(controller.isLoading, isFalse);
    });

    test('読み込みの最中は isLoading が true になる', () async {
      final loadingStates = <bool>[];
      controller.addListener(() => loadingStates.add(controller.isLoading));

      await controller.loadFriends();

      expect(loadingStates, [true, false]);
    });
  });

  group('検索と申請', () {
    test('search で検索結果を取得する（前後の空白は除く）', () async {
      repository.searchResults = [
        const AppUser(userId: 'a', username: 'alice'),
      ];

      final error = await controller.search('  ali ');

      expect(error, isNull);
      expect(repository.calls, ['search:ali']);
      expect(controller.searchResults.single.username, 'alice');
      expect(controller.isSearching, isFalse);
    });

    test('search が失敗したら、結果を空にしてエラーメッセージを返す', () async {
      repository.searchResults = [
        const AppUser(userId: 'a', username: 'alice'),
      ];
      await controller.search('ali');
      repository.errorToThrow = const ApiException(
        '検索するユーザー名は 1〜20 文字で指定してください',
      );

      final error = await controller.search('ali');

      expect(error, contains('1〜20'));
      expect(controller.searchResults, isEmpty);
    });

    test('sendRequest が成功したら、申請済みとして記録する', () async {
      final error = await controller.sendRequest('a');

      expect(error, isNull);
      expect(repository.calls, ['send:a']);
      expect(controller.requestedUserIds, {'a'});
    });

    test('sendRequest が失敗したら、エラーメッセージを返し、申請済みにしない', () async {
      repository.errorToThrow = const ApiException(
        'すでにフレンド申請中、またはフレンドです',
        statusCode: 409,
      );

      final error = await controller.sendRequest('a');

      expect(error, contains('すでに'));
      expect(controller.requestedUserIds, isEmpty);
    });

    test('clearSearch で検索結果と申請済みの記録を消す', () async {
      repository.searchResults = [
        const AppUser(userId: 'a', username: 'alice'),
      ];
      await controller.search('a');
      await controller.sendRequest('a');

      controller.clearSearch();

      expect(controller.searchResults, isEmpty);
      expect(controller.requestedUserIds, isEmpty);
    });
  });

  group('承認・拒否・取り消し・削除', () {
    test('accept は承認し、申請とフレンドの両方を読み直す', () async {
      final error = await controller.accept('a');

      expect(error, isNull);
      expect(repository.calls.first, 'accept:a');
      expect(repository.calls, containsAll(['requests', 'list']));
    });

    test('reject は拒否し、申請を読み直す', () async {
      await controller.reject('a');

      expect(repository.calls, ['reject:a', 'requests']);
    });

    test('cancel は取り消し、申請を読み直す', () async {
      await controller.cancel('a');

      expect(repository.calls, ['cancel:a', 'requests']);
    });

    test('deleteFriend は削除し、フレンドを読み直す', () async {
      await controller.deleteFriend('a');

      expect(repository.calls, ['delete:a', 'list']);
    });

    test('操作が失敗したら、エラーメッセージを返す', () async {
      repository.errorToThrow = const ApiException(
        '対象のフレンド申請がありません',
        statusCode: 404,
      );

      final error = await controller.accept('a');

      expect(error, '対象のフレンド申請がありません');
    });
  });
}
