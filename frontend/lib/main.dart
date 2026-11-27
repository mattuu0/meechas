import 'dart:async';

import 'package:firebase_core/firebase_core.dart';
import 'package:flutter/widgets.dart';
import 'package:http/http.dart' as http;
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'app.dart';
import 'config/app_config.dart';
import 'controller/friend_controller.dart';
import 'controller/nearby_friend_controller.dart';
import 'controller/session_controller.dart';
import 'controller/setting_controller.dart';
import 'repository/api_client.dart';
import 'repository/auth_api.dart';
import 'repository/friend_repository.dart';
import 'repository/location_repository.dart';
import 'repository/setting_repository.dart';
import 'repository/user_repository.dart';
import 'service/auth_gateway.dart';
import 'service/dev_auth_gateway.dart';
import 'service/firebase_auth_gateway.dart';
import 'service/heading_provider.dart';
import 'service/location_monitor.dart';
import 'service/location_provider.dart';
import 'service/notification_service.dart';
import 'service/preference_store.dart';
import 'service/secure_store.dart';
import 'service/token_manager.dart';

/// アプリのエントリーポイント。依存関係の組み立てと起動だけを行う。
/// （repository → service → controller の順に、内側から作る）
Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();

  final config = AppConfig.fromEnvironment();

  // ログインに使う認証基盤。Firebase を使うときだけ、Firebase を初期化する。
  final AuthGateway gateway;
  if (config.authMode == AuthMode.firebase) {
    await Firebase.initializeApp();
    gateway = FirebaseAuthGateway();
  } else {
    gateway = DevAuthGateway(const FlutterSecureStore());
  }

  final httpClient = http.Client();
  final tokenManager = TokenManager(
    gateway: gateway,
    authApi: AuthApi(baseUrl: config.authBaseUrl, httpClient: httpClient),
  );
  final apiClient = ApiClient(
    baseUrl: config.apiBaseUrl,
    tokenProvider: tokenManager,
    httpClient: httpClient,
  );

  final userRepository = UserRepository(apiClient);
  final friendRepository = FriendRepository(apiClient);
  final settingRepository = SettingRepository(apiClient);
  final locationRepository = LocationRepository(apiClient);

  final notificationService = LocalNotificationService();
  await notificationService.initialize();

  final preferences = SharedPreferenceStore(
    await SharedPreferences.getInstance(),
  );
  final settingController = SettingController(
    repository: settingRepository,
    preferences: preferences,
  );

  final locationMonitor = LocationMonitor(
    provider: GeolocatorLocationProvider(),
    repository: locationRepository,
    notificationService: notificationService,
    interval: config.locationPostInterval,
    isNotificationEnabled: () => settingController.notificationsEnabled,
  );

  // ログインしたら位置情報の監視と通知を開始し、ログアウトしたら止める。
  final sessionController = SessionController(
    gateway: gateway,
    tokenProvider: tokenManager,
    userRepository: userRepository,
    onSignedIn: () =>
        unawaited(_startMonitoring(locationMonitor, notificationService)),
    onSignedOut: () => unawaited(locationMonitor.stop()),
  )..initialize();

  runApp(
    MultiProvider(
      providers: [
        ChangeNotifierProvider<SessionController>.value(
          value: sessionController,
        ),
        ChangeNotifierProvider<SettingController>.value(
          value: settingController,
        ),
        ChangeNotifierProvider<FriendController>(
          create: (context) => FriendController(friendRepository),
        ),
        ChangeNotifierProvider<NearbyFriendController>(
          create: (context) => NearbyFriendController(
            locationMonitor,
            headingProvider: CompassHeadingProvider(),
          ),
        ),
        Provider<SettingRepository>.value(value: settingRepository),
      ],
      child: const MeechaApp(),
    ),
  );
}

/// 位置情報の監視と通知を開始する。
///
/// 許可のダイアログは同時に 2 つ出せない（片方が無視される）ので、await で 1 つずつ済ませる。
/// 通知の許可を先に求めるのは、iOS で位置情報の許可の流れが止まっても、通知の許可を必ず求めるため。
Future<void> _startMonitoring(
  LocationMonitor locationMonitor,
  NotificationService notificationService,
) async {
  // Android 13 以降は、位置情報のフォアグラウンドサービスの通知を出すためにも、通知の許可が必要。
  await notificationService.requestPermission();
  await locationMonitor.start();
}
