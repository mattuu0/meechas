/// 申請中のフレンド申請 1 件分の情報。
class PendingRequest {
  const PendingRequest({
    required this.userId,
    required this.username,
    required this.requestedAt,
    this.icon = '',
  });

  /// 申請の相手のユーザー ID。
  final String userId;
  final String username;
  final String icon;
  final DateTime requestedAt;

  factory PendingRequest.fromJson(Map<String, dynamic> json) {
    return PendingRequest(
      userId: json['user_id'] as String,
      username: json['username'] as String,
      icon: json['icon'] as String? ?? '',
      requestedAt: DateTime.parse(json['requested_at'] as String),
    );
  }
}

/// 自分に届いた申請（承認前）と、自分が送った申請（申請中）の一覧。
class FriendRequests {
  const FriendRequests({required this.received, required this.sent});

  /// 自分に届いた申請。
  final List<PendingRequest> received;

  /// 自分が送った申請。
  final List<PendingRequest> sent;

  factory FriendRequests.fromJson(Map<String, dynamic> json) {
    List<PendingRequest> parse(Object? value) {
      final items = (value as List<dynamic>? ?? const <dynamic>[]);
      return items
          .map((item) => PendingRequest.fromJson(item as Map<String, dynamic>))
          .toList();
    }

    return FriendRequests(
      received: parse(json['received']),
      sent: parse(json['sent']),
    );
  }
}
