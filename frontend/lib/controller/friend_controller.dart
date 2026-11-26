import 'package:flutter/foundation.dart';

import '../model/api_exception.dart';
import '../model/app_user.dart';
import '../model/friend.dart';
import '../model/pending_request.dart';
import '../repository/friend_repository.dart';

/// フレンド画面（フレンド・承認前・申請中の 3 タブ）と、ユーザー検索の状態を管理する。
///
/// 操作系のメソッド（承認・削除など）は、失敗したときのエラーメッセージを返す。
/// 成功したときは null を返す。画面側はそれをスナックバーなどで表示する。
class FriendController extends ChangeNotifier {
  FriendController(this._repository);

  final FriendRepository _repository;

  List<Friend> _friends = const [];
  List<PendingRequest> _received = const [];
  List<PendingRequest> _sent = const [];
  List<AppUser> _searchResults = const [];
  final Set<String> _requestedUserIds = {};
  bool _isLoading = false;
  bool _isSearching = false;
  String? _loadError;

  /// フレンドの一覧。
  List<Friend> get friends => _friends;

  /// 自分に届いた申請（承認前タブ）。
  List<PendingRequest> get received => _received;

  /// 自分が送った申請（申請中タブ）。
  List<PendingRequest> get sent => _sent;

  /// ユーザー検索の結果。
  List<AppUser> get searchResults => _searchResults;

  /// 申請を送ったばかりのユーザー ID（ボタンを「申請済み」にするため）。
  Set<String> get requestedUserIds => Set.unmodifiable(_requestedUserIds);

  bool get isLoading => _isLoading;
  bool get isSearching => _isSearching;

  /// 一覧の読み込みに失敗したときのメッセージ。
  String? get loadError => _loadError;

  /// フレンドの一覧を読み込む。
  Future<void> loadFriends() {
    return _load(() async => _friends = await _repository.list());
  }

  /// 申請中の一覧（届いた申請・送った申請）を読み込む。
  Future<void> loadRequests() {
    return _load(() async {
      final requests = await _repository.requests();
      _received = requests.received;
      _sent = requests.sent;
    });
  }

  /// ユーザー名でユーザーを検索する。
  Future<String?> search(String username) async {
    _isSearching = true;
    notifyListeners();

    try {
      _searchResults = await _repository.search(username.trim());
      return null;
    } on ApiException catch (error) {
      _searchResults = const [];
      return error.message;
    } finally {
      _isSearching = false;
      notifyListeners();
    }
  }

  /// 検索結果と、申請済みの記録を消す（検索画面を閉じたとき）。
  void clearSearch() {
    _searchResults = const [];
    _requestedUserIds.clear();
    notifyListeners();
  }

  /// フレンド申請を送る。
  Future<String?> sendRequest(String userId) {
    return _perform(() async {
      await _repository.send(userId);
      _requestedUserIds.add(userId);
    });
  }

  /// 届いた申請を承認する。承認するとフレンドになるので、両方の一覧を読み直す。
  Future<String?> accept(String userId) async {
    final error = await _perform(() => _repository.accept(userId));
    await Future.wait([loadRequests(), loadFriends()]);
    return error;
  }

  /// 届いた申請を拒否する。
  Future<String?> reject(String userId) async {
    final error = await _perform(() => _repository.reject(userId));
    await loadRequests();
    return error;
  }

  /// 送った申請を取り消す。
  Future<String?> cancel(String userId) async {
    final error = await _perform(() => _repository.cancel(userId));
    await loadRequests();
    return error;
  }

  /// フレンドを削除する。
  Future<String?> deleteFriend(String userId) async {
    final error = await _perform(() => _repository.delete(userId));
    await loadFriends();
    return error;
  }

  /// 一覧の読み込みを実行し、読み込み中の表示とエラーを管理する。
  Future<void> _load(Future<void> Function() action) async {
    _isLoading = true;
    _loadError = null;
    notifyListeners();

    try {
      await action();
    } on ApiException catch (error) {
      _loadError = error.message;
    }

    _isLoading = false;
    notifyListeners();
  }

  /// 操作を実行し、失敗したらそのエラーメッセージを返す。
  Future<String?> _perform(Future<void> Function() action) async {
    try {
      await action();
      return null;
    } on ApiException catch (error) {
      return error.message;
    } finally {
      notifyListeners();
    }
  }
}
