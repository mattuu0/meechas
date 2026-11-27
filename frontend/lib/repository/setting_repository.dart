import '../model/ignore_area.dart';
import 'api_client.dart';

/// 設定（通知距離・除外範囲）の API 呼び出しをまとめる。
class SettingRepository {
  SettingRepository(this._apiClient);

  final ApiClient _apiClient;

  /// 通知距離（メートル）を取得する。
  Future<int> getRadius() async {
    final json =
        await _apiClient.get('/setting/radius') as Map<String, dynamic>;
    return (json['radius_meters'] as num).toInt();
  }

  /// 通知距離（メートル）を更新する。
  Future<void> updateRadius(int radiusMeters) async {
    await _apiClient.put(
      '/setting/radius',
      body: {'radius_meters': radiusMeters},
    );
  }

  /// 除外範囲（プライベート範囲）の一覧を取得する。
  Future<List<IgnoreArea>> getIgnoreAreas() async {
    final json =
        await _apiClient.get('/setting/ignores') as Map<String, dynamic>;
    final ignores = json['ignores'] as List<dynamic>? ?? const <dynamic>[];
    return ignores
        .map((ignore) => IgnoreArea.fromJson(ignore as Map<String, dynamic>))
        .toList();
  }

  /// 除外範囲を、渡した一覧にすべて置き換える。
  Future<void> replaceIgnoreAreas(List<IgnoreArea> areas) async {
    await _apiClient.put(
      '/setting/ignores',
      body: {'ignores': areas.map((area) => area.toJson()).toList()},
    );
  }
}
