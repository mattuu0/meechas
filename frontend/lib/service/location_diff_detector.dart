import '../model/nearby_friend.dart';

/// 前回の結果と比べて、新しく近くに来たフレンドを見つける。
/// 旧アプリの LocationDiffDetector に相当する。
///
/// 「近づいてきた」ときだけ通知したいので、前回もいたフレンドは含めない。
/// いったん離れてから戻ってきたフレンドは、また新しく近くに来たものとして扱う。
class LocationDiffDetector {
  /// 前回、近くにいたフレンドのユーザー ID。まだ 1 回も受け取っていなければ null。
  Set<String>? _previousUserIds;

  /// 今回の結果から、新しく近くに来たフレンドを返す。
  List<NearbyFriend> detectAdded(LocationResult? result) {
    if (result == null) {
      return const [];
    }

    final previousUserIds = _previousUserIds;
    _previousUserIds = result.friends.map((friend) => friend.userId).toSet();

    // 初回は、いま近くにいる全員を「新しく来た」ものとして扱う。
    if (previousUserIds == null) {
      return List.of(result.friends);
    }
    return result.friends
        .where((friend) => !previousUserIds.contains(friend.userId))
        .toList();
  }

  /// 保持している前回の結果を捨てる（ログアウト時など）。
  void reset() {
    _previousUserIds = null;
  }
}
