/// フレンド 1 人分の情報。
class Friend {
  const Friend({
    required this.userId,
    required this.username,
    required this.since,
    this.icon = '',
  });

  final String userId;
  final String username;
  final String icon;

  /// フレンドになった日時。
  final DateTime since;

  factory Friend.fromJson(Map<String, dynamic> json) {
    return Friend(
      userId: json['user_id'] as String,
      username: json['username'] as String,
      icon: json['icon'] as String? ?? '',
      since: DateTime.parse(json['since'] as String),
    );
  }
}
