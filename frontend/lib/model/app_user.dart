/// ユーザー 1 人分の情報（自分、検索結果など）。
class AppUser {
  const AppUser({required this.userId, required this.username});

  /// ユーザー ID（UUID）。
  final String userId;

  /// ユーザー名。
  final String username;

  /// backend の JSON（`{"user_id": "...", "username": "..."}`）から作る。
  factory AppUser.fromJson(Map<String, dynamic> json) {
    return AppUser(
      userId: json['user_id'] as String,
      username: json['username'] as String,
    );
  }
}
