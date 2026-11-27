import 'package:flutter/foundation.dart';

import '../model/api_exception.dart';
import '../repository/setting_repository.dart';
import '../service/preference_store.dart';

/// 設定画面の状態（通知する距離、通知のオン・オフ）を管理する。
class SettingController extends ChangeNotifier {
  SettingController({required this._repository, required this._preferences})
    : _notificationsEnabled =
          _preferences.getBool(notificationsEnabledKey) ?? true;

  /// 通知のオン・オフを端末に保存するときのキー。
  static const String notificationsEnabledKey = 'notifications_enabled';

  /// 通知する距離として選べる値（メートル）。旧アプリと同じ。
  static const List<int> radiusOptions = [50, 200, 500, 1000, 3000, 5000];

  final SettingRepository _repository;
  final PreferenceStore _preferences;

  int _radiusMeters = 1000;
  bool _notificationsEnabled;

  /// 現在の通知距離（メートル）。
  int get radiusMeters => _radiusMeters;

  /// 近くにフレンドが来たときに通知を出すか。
  bool get notificationsEnabled => _notificationsEnabled;

  /// backend から通知距離を読み込む。
  Future<void> load() async {
    try {
      _radiusMeters = await _repository.getRadius();
      notifyListeners();
    } on ApiException catch (error) {
      debugPrint('通知距離の取得に失敗しました: ${error.message}');
    }
  }

  /// 通知距離を更新する。失敗したらエラーメッセージを返す。
  Future<String?> updateRadius(int radiusMeters) async {
    try {
      await _repository.updateRadius(radiusMeters);
      _radiusMeters = radiusMeters;
      notifyListeners();
      return null;
    } on ApiException catch (error) {
      return error.message;
    }
  }

  /// 通知のオン・オフを切り替え、端末に保存する。
  Future<void> setNotificationsEnabled(bool enabled) async {
    _notificationsEnabled = enabled;
    notifyListeners();
    await _preferences.setBool(notificationsEnabledKey, enabled);
  }
}
