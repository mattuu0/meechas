/// 除外範囲（プライベート範囲）。この円の中では位置を共有しない。
class IgnoreArea {
  const IgnoreArea({
    required this.name,
    required this.latitude,
    required this.longitude,
    required this.radiusMeters,
  });

  /// 範囲の名前。
  final String name;

  /// 中心の座標。
  final double latitude;
  final double longitude;

  /// 半径（メートル）。
  final int radiusMeters;

  factory IgnoreArea.fromJson(Map<String, dynamic> json) {
    return IgnoreArea(
      name: (json['name'] as String?) ?? '',
      latitude: (json['latitude'] as num).toDouble(),
      longitude: (json['longitude'] as num).toDouble(),
      radiusMeters: (json['radius_meters'] as num).toInt(),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'name': name,
      'latitude': latitude,
      'longitude': longitude,
      'radius_meters': radiusMeters,
    };
  }
}
