import '../model/app_user.dart';
import '../model/friend.dart';
import '../model/pending_request.dart';
import 'api_client.dart';

/// フレンド機能の API 呼び出しをまとめる。
class FriendRepository {
  FriendRepository(this._apiClient);

  final ApiClient _apiClient;

  /// ユーザー名の前方一致でユーザーを検索する。
  Future<List<AppUser>> search(String username) async {
    final json = await _apiClient.get(
      '/friend/search',
      query: {'username': username},
    ) as Map<String, dynamic>;
    final users = json['users'] as List<dynamic>? ?? const <dynamic>[];
    return users
        .map((user) => AppUser.fromJson(user as Map<String, dynamic>))
        .toList();
  }

  /// フレンド申請を送る。
  Future<void> send(String userId) => _postUserId('/friend/send', userId);

  /// 届いた申請を承認する。[userId] は申請を送ってきた相手。
  Future<void> accept(String userId) => _postUserId('/friend/accept', userId);

  /// 届いた申請を拒否する。[userId] は申請を送ってきた相手。
  Future<void> reject(String userId) => _postUserId('/friend/reject', userId);

  /// 送った申請を取り消す。[userId] は申請を送った相手。
  Future<void> cancel(String userId) => _postUserId('/friend/cancel', userId);

  /// フレンドを削除する。
  Future<void> delete(String userId) => _postUserId('/friend/delete', userId);

  /// フレンドの一覧を取得する。
  Future<List<Friend>> list() async {
    final json = await _apiClient.get('/friend/list') as Map<String, dynamic>;
    final friends = json['friends'] as List<dynamic>? ?? const <dynamic>[];
    return friends
        .map((friend) => Friend.fromJson(friend as Map<String, dynamic>))
        .toList();
  }

  /// 申請中の一覧（届いた申請と、送った申請）を取得する。
  Future<FriendRequests> requests() async {
    final json =
        await _apiClient.get('/friend/requests') as Map<String, dynamic>;
    return FriendRequests.fromJson(json);
  }

  Future<void> _postUserId(String path, String userId) async {
    await _apiClient.post(path, body: {'user_id': userId});
  }
}
