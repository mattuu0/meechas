import 'ignore_area.dart';
import '../service/location_provider.dart';

/// 地図上に置いた、プライベート範囲のピン（編集中の 1 件分）。
class IgnorePin {
  const IgnorePin({
    required this.id,
    required this.point,
    required this.radiusMeters,
    this.name = defaultName,
  });

  /// 新しく置いたピンに付ける名前。
  static const String defaultName = 'プライベート範囲';

  /// 画面内でピンを区別するための ID（backend には送らない）。
  final String id;

  /// ピンの位置（範囲の中心）。
  final GeoPoint point;

  /// 範囲の半径（メートル）。
  final int radiusMeters;

  final String name;

  IgnorePin copyWith({GeoPoint? point, int? radiusMeters}) {
    return IgnorePin(
      id: id,
      point: point ?? this.point,
      radiusMeters: radiusMeters ?? this.radiusMeters,
      name: name,
    );
  }

  /// backend に送る除外範囲に変換する。
  IgnoreArea toArea() {
    return IgnoreArea(
      name: name,
      latitude: point.latitude,
      longitude: point.longitude,
      radiusMeters: radiusMeters,
    );
  }
}
