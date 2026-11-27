/// 近くにいるフレンド 1 人分の情報。
class NearbyFriend {
  const NearbyFriend({
    required this.userId,
    required this.username,
    required this.distanceMeters,
    required this.latitude,
    required this.longitude,
    this.icon = '',
  });

  final String userId;
  final String username;
  final String icon;

  /// 自分からの距離（メートル）。
  final int distanceMeters;

  /// フレンドの位置。
  final double latitude;
  final double longitude;

  factory NearbyFriend.fromJson(Map<String, dynamic> json) {
    return NearbyFriend(
      userId: json['user_id'] as String,
      username: json['username'] as String,
      icon: json['icon'] as String? ?? '',
      distanceMeters: (json['distance_meters'] as num).toInt(),
      latitude: (json['latitude'] as num).toDouble(),
      longitude: (json['longitude'] as num).toDouble(),
    );
  }
}

/// 位置情報を更新したときの backend からの結果。
class LocationResult {
  const LocationResult({required this.shared, required this.friends});

  /// false のときは、除外範囲（プライベート範囲）の中にいるため、位置を共有していない。
  final bool shared;

  /// 近くにいるフレンド（近い順）。
  final List<NearbyFriend> friends;

  factory LocationResult.fromJson(Map<String, dynamic> json) {
    final items = (json['friends'] as List<dynamic>? ?? const <dynamic>[]);
    return LocationResult(
      shared: json['shared'] as bool,
      friends: items
          .map((item) => NearbyFriend.fromJson(item as Map<String, dynamic>))
          .toList(),
    );
  }
}
