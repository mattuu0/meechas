import '../model/nearby_friend.dart';
import 'api_client.dart';

/// 位置情報の API 呼び出しをまとめる。
class LocationRepository {
  LocationRepository(this._apiClient);

  final ApiClient _apiClient;

  /// 自分の位置を更新し、近くにいるフレンドを取得する。
  Future<LocationResult> post(double latitude, double longitude) async {
    final json = await _apiClient.post(
      '/location/post',
      body: {'latitude': latitude, 'longitude': longitude},
    ) as Map<String, dynamic>;
    return LocationResult.fromJson(json);
  }
}
