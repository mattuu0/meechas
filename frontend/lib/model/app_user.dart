/// ユーザー 1 人分の情報（自分、検索結果など）。
class AppUser {
  const AppUser({required this.userId, required this.username, this.icon = ''});

  /// ユーザー ID（UUID）。
  final String userId;

  /// ユーザー名。
  final String username;

  /// アイコンの絵文字。未設定なら空文字（ユーザー名の頭文字を表示する）。
  final String icon;

  /// backend の JSON（`{"user_id": "...", "username": "..."}`）から作る。
  factory AppUser.fromJson(Map<String, dynamic> json) {
    return AppUser(
      userId: json['user_id'] as String,
      username: json['username'] as String,
      icon: json['icon'] as String? ?? '',
    );
  }
}
