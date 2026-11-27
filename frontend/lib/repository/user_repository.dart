import '../model/api_exception.dart';
import '../model/app_user.dart';
import 'api_client.dart';

/// 自分のプロフィールの取得と登録を行う。
class UserRepository {
  UserRepository(this._apiClient);

  final ApiClient _apiClient;

  /// 自分のプロフィールを取得する。まだ登録していなければ null を返す。
  Future<AppUser?> fetchMe() async {
    try {
      final json = await _apiClient.get('/user/me') as Map<String, dynamic>;
      return AppUser.fromJson(json);
    } on ApiException catch (error) {
      if (error.isNotFound) {
        return null;
      }
      rethrow;
    }
  }

  /// ユーザー名を変更する。
  Future<AppUser> updateUsername(String username) async {
    final json = await _apiClient.put(
      '/user/me',
      body: {'username': username},
    ) as Map<String, dynamic>;
    return AppUser.fromJson(json);
  }

  /// アイコン（絵文字）を変更する。空文字でアイコンを外す。
  Future<AppUser> updateIcon(String icon) async {
    final json = await _apiClient.put(
      '/user/me/icon',
      body: {'icon': icon},
    ) as Map<String, dynamic>;
    return AppUser.fromJson(json);
  }

  /// 初回ログイン後に、ユーザー名を登録する。
  Future<AppUser> register(String username) async {
    final json = await _apiClient.post(
      '/user/me',
      body: {'username': username},
    ) as Map<String, dynamic>;
    return AppUser.fromJson(json);
  }
}
