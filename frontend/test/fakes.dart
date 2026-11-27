import 'dart:async';

import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/app_user.dart';
import 'package:meecha/model/friend.dart';
import 'package:meecha/model/ignore_area.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/model/pending_request.dart';
import 'package:meecha/repository/access_token_provider.dart';
import 'package:meecha/repository/friend_repository.dart';
import 'package:meecha/repository/location_repository.dart';
import 'package:meecha/repository/setting_repository.dart';
import 'package:meecha/repository/user_repository.dart';
import 'package:meecha/service/auth_gateway.dart';
import 'package:meecha/service/location_provider.dart';
import 'package:meecha/service/notification_service.dart';
import 'package:meecha/service/preference_store.dart';
import 'package:meecha/service/secure_store.dart';

// このファイルには、テストで使う偽物（fake）をまとめている。
// 本物の通信・端末の機能・認証基盤を使わずに、成功・失敗を自由に再現するために使う。
// repository は public なメソッドだけを `implements` で実装し、呼び出しを calls に記録する。

/// テストで使う、固定のアクセストークンを返す偽物。
class FakeAccessTokenProvider implements AccessTokenProvider {
  FakeAccessTokenProvider({this.token = 'test-token'});

  String? token;
  int clearCount = 0;

  @override
  Future<String?> getAccessToken() async => token;

  @override
  void clear() => clearCount++;
}

/// メモリ上の SecureStore。
class FakeSecureStore implements SecureStore {
  final Map<String, String> values = {};

  @override
  Future<String?> read(String key) async => values[key];

  @override
  Future<void> write(String key, String value) async => values[key] = value;

  @override
  Future<void> delete(String key) async => values.remove(key);
}

/// メモリ上の PreferenceStore。
class FakePreferenceStore implements PreferenceStore {
  final Map<String, bool> values = {};

  @override
  bool? getBool(String key) => values[key];

  @override
  Future<void> setBool(String key, bool value) async => values[key] = value;
}

/// 認証基盤の偽物。ログイン済みかどうかや、失敗を自由に設定できる。
class FakeAuthGateway implements AuthGateway {
  FakeAuthGateway({this.signedIn = false});

  bool signedIn;

  /// 次のログイン操作で投げる例外。null なら成功する。
  AuthException? errorToThrow;

  final List<String> calls = [];

  @override
  String get providerName => 'fake';

  @override
  Future<bool> isSignedIn() async => signedIn;

  @override
  Future<String?> loadCredential() async => signedIn ? 'credential' : null;

  @override
  Future<void> signInWithEmail(String email, String password) =>
      _login('signInWithEmail:$email');

  @override
  Future<void> signUpWithEmail(String email, String password) =>
      _login('signUpWithEmail:$email');

  @override
  Future<void> signInWithGoogle() => _login('signInWithGoogle');

  @override
  Future<void> sendPasswordReset(String email) async {
    calls.add('sendPasswordReset:$email');
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
  }

  bool passwordAccount = true;

  @override
  Future<bool> hasPassword() async => passwordAccount;

  @override
  Future<void> changeEmail({
    required String newEmail,
    required String currentPassword,
  }) async {
    calls.add('changeEmail:$newEmail');
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
  }

  @override
  Future<void> changePassword({
    required String currentPassword,
    required String newPassword,
  }) async {
    calls.add('changePassword');
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
  }

  @override
  Future<void> signOut() async {
    calls.add('signOut');
    signedIn = false;
  }

  Future<void> _login(String call) async {
    calls.add(call);
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    signedIn = true;
  }
}

/// ユーザー（プロフィール）の偽物。
class FakeUserRepository implements UserRepository {
  /// fetchMe が返すユーザー。null なら「未登録」を表す。
  AppUser? me;

  /// 次の呼び出しで投げる例外。
  ApiException? errorToThrow;

  final List<String> registeredUsernames = [];

  @override
  Future<AppUser?> fetchMe() async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    return me;
  }

  @override
  Future<AppUser> updateUsername(String username) async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    me = AppUser(userId: me?.userId ?? 'user-me', username: username);
    return me!;
  }

  @override
  Future<AppUser> updateIcon(String icon) async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    me = AppUser(
      userId: me?.userId ?? 'user-me',
      username: me?.username ?? '',
      icon: icon,
    );
    return me!;
  }

  @override
  Future<AppUser> register(String username) async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    registeredUsernames.add(username);
    me = AppUser(userId: 'user-me', username: username);
    return me!;
  }
}

/// フレンド機能の偽物。呼び出しを calls に記録する。
class FakeFriendRepository implements FriendRepository {
  List<Friend> friends = [];
  List<PendingRequest> received = [];
  List<PendingRequest> sent = [];
  List<AppUser> searchResults = [];

  /// 次の呼び出しで投げる例外。
  ApiException? errorToThrow;

  final List<String> calls = [];

  void _check() {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
  }

  @override
  Future<List<AppUser>> search(String username) async {
    calls.add('search:$username');
    _check();
    return searchResults;
  }

  @override
  Future<void> send(String userId) async {
    calls.add('send:$userId');
    _check();
  }

  @override
  Future<void> accept(String userId) async {
    calls.add('accept:$userId');
    _check();
  }

  @override
  Future<void> reject(String userId) async {
    calls.add('reject:$userId');
    _check();
  }

  @override
  Future<void> cancel(String userId) async {
    calls.add('cancel:$userId');
    _check();
  }

  @override
  Future<void> delete(String userId) async {
    calls.add('delete:$userId');
    _check();
  }

  @override
  Future<List<Friend>> list() async {
    calls.add('list');
    _check();
    return friends;
  }

  @override
  Future<FriendRequests> requests() async {
    calls.add('requests');
    _check();
    return FriendRequests(received: received, sent: sent);
  }
}

/// 設定の偽物。
class FakeSettingRepository implements SettingRepository {
  int radius = 1000;
  List<IgnoreArea> ignoreAreas = [];

  ApiException? errorToThrow;

  /// replaceIgnoreAreas に渡された内容の履歴。
  final List<List<IgnoreArea>> savedIgnoreAreas = [];

  @override
  Future<int> getRadius() async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    return radius;
  }

  @override
  Future<void> updateRadius(int radiusMeters) async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    radius = radiusMeters;
  }

  @override
  Future<List<IgnoreArea>> getIgnoreAreas() async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    return ignoreAreas;
  }

  @override
  Future<void> replaceIgnoreAreas(List<IgnoreArea> areas) async {
    if (errorToThrow != null) {
      throw errorToThrow!;
    }
    ignoreAreas = areas;
    savedIgnoreAreas.add(areas);
  }
}

/// 位置情報の送信の偽物。送られた位置を記録し、用意した結果を順に返す。
class FakeLocationRepository implements LocationRepository {
  /// post が返す結果。先頭から順に返し、尽きたら最後の結果を返し続ける。
  final List<LocationResult> results = [];

  /// true の間は、post が通信エラーを投げる。
  bool shouldFail = false;

  final List<GeoPoint> postedPoints = [];

  @override
  Future<LocationResult> post(double latitude, double longitude) async {
    postedPoints.add(GeoPoint(latitude, longitude));
    if (shouldFail) {
      throw const ApiException('サーバーに接続できませんでした');
    }
    if (results.length > 1) {
      return results.removeAt(0);
    }
    return results.isEmpty
        ? const LocationResult(shared: true, friends: [])
        : results.first;
  }
}

/// 位置情報の提供元の偽物。テストから位置を流せる。
class FakeLocationProvider implements LocationProvider {
  bool permissionGranted = true;

  /// currentPosition が返す位置。null なら取得できなかった扱い。
  GeoPoint? initialPosition;

  /// 設定すると、currentPosition はこれが完了するまで返らない（取得に時間がかかる場面の再現用）。
  Completer<GeoPoint?>? pendingPosition;
  final StreamController<GeoPoint> controller =
      StreamController<GeoPoint>.broadcast();

  @override
  Future<bool> requestPermission() async => permissionGranted;

  @override
  Future<GeoPoint?> currentPosition() async =>
      pendingPosition?.future ?? initialPosition;

  @override
  Stream<GeoPoint> positionStream() => controller.stream;
}

/// 通知の偽物。通知しようとしたフレンドを記録する。
class FakeNotificationService implements NotificationService {
  final List<NearbyFriend> notified = [];
  int permissionRequestCount = 0;

  @override
  Future<void> initialize() async {}

  @override
  Future<void> requestPermission() async => permissionRequestCount++;

  @override
  Future<void> notifyNearbyFriend(NearbyFriend friend) async =>
      notified.add(friend);
}

/// テストで使う、近くのフレンドを手早く作る関数。
NearbyFriend nearbyFriend(
  String userId, {
  String? username,
  int distanceMeters = 100,
}) {
  return NearbyFriend(
    userId: userId,
    username: username ?? userId,
    distanceMeters: distanceMeters,
    latitude: 35.0,
    longitude: 139.0,
  );
}
