import 'package:flutter_secure_storage/flutter_secure_storage.dart';

/// 秘匿したい文字列を端末に保存する。旧アプリの Keychain に相当する。
///
/// テストで本物のストレージを使わずに済むよう、インターフェースにしている。
abstract class SecureStore {
  Future<String?> read(String key);
  Future<void> write(String key, String value);
  Future<void> delete(String key);
}

/// flutter_secure_storage（iOS の Keychain、Android の Keystore）を使った実装。
class FlutterSecureStore implements SecureStore {
  const FlutterSecureStore([this._storage = const FlutterSecureStorage()]);

  final FlutterSecureStorage _storage;

  @override
  Future<String?> read(String key) => _storage.read(key: key);

  @override
  Future<void> write(String key, String value) =>
      _storage.write(key: key, value: value);

  @override
  Future<void> delete(String key) => _storage.delete(key: key);
}
