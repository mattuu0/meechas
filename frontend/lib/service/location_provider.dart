import 'package:flutter/foundation.dart';
import 'package:geolocator/geolocator.dart';

/// 緯度経度。
class GeoPoint {
  const GeoPoint(this.latitude, this.longitude);

  final double latitude;
  final double longitude;

  @override
  bool operator ==(Object other) =>
      other is GeoPoint &&
      other.latitude == latitude &&
      other.longitude == longitude;

  @override
  int get hashCode => Object.hash(latitude, longitude);
}

/// 端末の現在地を提供する。
///
/// LocationMonitor が端末の GPS に直接依存しないよう、インターフェースにしている。
/// テストでは偽物に差し替える。
abstract class LocationProvider {
  /// 位置情報の利用許可を求める。使える状態なら true。
  Future<bool> requestPermission();

  /// 今の現在地を 1 回だけ取得する。取れなければ null。
  ///
  /// positionStream は「一定距離動いたとき」に流れるので、最初の 1 回を待たずに
  /// 地図に自分のピンを出すために使う。
  Future<GeoPoint?> currentPosition();

  /// 現在地の更新を流す。
  Stream<GeoPoint> positionStream();
}

/// geolocator を使った実装。アプリがバックグラウンドでも位置を取得し続ける。
class GeolocatorLocationProvider implements LocationProvider {
  /// この距離（メートル）以上動いたら、位置を更新する。旧アプリと同じ 10m。
  static const int distanceFilterMeters = 10;

  @override
  Future<bool> requestPermission() async {
    if (!await Geolocator.isLocationServiceEnabled()) {
      return false;
    }

    var permission = await Geolocator.checkPermission();
    if (permission == LocationPermission.denied) {
      permission = await Geolocator.requestPermission();
    }
    // 「使用中のみ」の許可なら、バックグラウンドでも使える「常に」への変更をもう一度求める。
    // （iOS では、この 2 回目の要求で「常に許可」の確認が出る）
    if (permission == LocationPermission.whileInUse) {
      permission = await Geolocator.requestPermission();
    }

    return permission == LocationPermission.always ||
        permission == LocationPermission.whileInUse;
  }

  @override
  Future<GeoPoint?> currentPosition() async {
    try {
      // まず端末が覚えている最後の位置（すぐ取れる）を使い、無ければ現在地を測る。
      final position =
          await Geolocator.getLastKnownPosition() ??
          await Geolocator.getCurrentPosition(
            locationSettings: const LocationSettings(
              accuracy: LocationAccuracy.high,
            ),
          ).timeout(const Duration(seconds: 20));
      return GeoPoint(position.latitude, position.longitude);
    } on Exception catch (error) {
      debugPrint('現在地の取得に失敗しました: $error');
      return null;
    }
  }

  @override
  Stream<GeoPoint> positionStream() {
    return Geolocator.getPositionStream(locationSettings: _settings())
        .map((position) => GeoPoint(position.latitude, position.longitude));
  }

  /// プラットフォームごとの位置取得の設定。
  LocationSettings _settings() {
    switch (defaultTargetPlatform) {
      case TargetPlatform.android:
        return AndroidSettings(
          accuracy: LocationAccuracy.high,
          distanceFilter: distanceFilterMeters,
          // バックグラウンドでも位置を取り続けるには、通知付きのフォアグラウンドサービスが必要。
          foregroundNotificationConfig: const ForegroundNotificationConfig(
            notificationTitle: 'meecha',
            notificationText: '近くのフレンドを探しています',
            enableWakeLock: true,
          ),
        );
      case TargetPlatform.iOS:
      case TargetPlatform.macOS:
        return AppleSettings(
          accuracy: LocationAccuracy.best,
          distanceFilter: distanceFilterMeters,
          pauseLocationUpdatesAutomatically: false,
          allowBackgroundLocationUpdates: true,
          showBackgroundLocationIndicator: true,
        );
      default:
        return const LocationSettings(
          accuracy: LocationAccuracy.best,
          distanceFilter: distanceFilterMeters,
        );
    }
  }
}
