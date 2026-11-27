import 'package:shared_preferences/shared_preferences.dart';

/// 端末に保存する設定値（真偽値）の読み書き。旧アプリの UserDefaults / AppStorage に相当する。
abstract class PreferenceStore {
  /// 保存済みの値を返す。未保存なら null。
  bool? getBool(String key);

  Future<void> setBool(String key, bool value);
}

/// shared_preferences を使った実装。
class SharedPreferenceStore implements PreferenceStore {
  const SharedPreferenceStore(this._preferences);

  final SharedPreferences _preferences;

  @override
  bool? getBool(String key) => _preferences.getBool(key);

  @override
  Future<void> setBool(String key, bool value) =>
      _preferences.setBool(key, value);
}
