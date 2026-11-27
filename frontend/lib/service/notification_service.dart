import 'package:flutter_local_notifications/flutter_local_notifications.dart';

import '../model/nearby_friend.dart';

/// ローカル通知。フレンドが近くに来たことを知らせる。
/// 旧アプリの LocalNotificationManager に相当する。
abstract class NotificationService {
  /// 通知の初期設定を行う。起動時に 1 回呼ぶ。
  Future<void> initialize();

  /// 通知の許可を利用者に求める。
  Future<void> requestPermission();

  /// フレンドが近くに来たことを通知する。
  Future<void> notifyNearbyFriend(NearbyFriend friend);
}

/// flutter_local_notifications を使った実装。
class LocalNotificationService implements NotificationService {
  LocalNotificationService([FlutterLocalNotificationsPlugin? plugin])
    : _plugin = plugin ?? FlutterLocalNotificationsPlugin();

  /// Android の通知チャンネル。
  static const String _channelId = 'nearby_friend';
  static const String _channelName = '接近通知';

  final FlutterLocalNotificationsPlugin _plugin;

  /// 通知 ID の連番。同じ ID だと前の通知を上書きしてしまうので、通知ごとに変える。
  int _nextId = 0;

  @override
  Future<void> initialize() async {
    const settings = InitializationSettings(
      android: AndroidInitializationSettings('@mipmap/ic_launcher'),
      // 許可の確認は、requestPermission で好きなタイミングに行う。
      iOS: DarwinInitializationSettings(
        requestAlertPermission: false,
        requestBadgePermission: false,
        requestSoundPermission: false,
      ),
    );
    await _plugin.initialize(settings: settings);
  }

  @override
  Future<void> requestPermission() async {
    await _plugin
        .resolvePlatformSpecificImplementation<
          AndroidFlutterLocalNotificationsPlugin
        >()
        ?.requestNotificationsPermission();
    await _plugin
        .resolvePlatformSpecificImplementation<
          IOSFlutterLocalNotificationsPlugin
        >()
        ?.requestPermissions(alert: true, badge: true, sound: true);
  }

  @override
  Future<void> notifyNearbyFriend(NearbyFriend friend) {
    const details = NotificationDetails(
      android: AndroidNotificationDetails(
        _channelId,
        _channelName,
        importance: Importance.high,
        priority: Priority.high,
      ),
      iOS: DarwinNotificationDetails(
        presentAlert: true,
        presentBadge: true,
        presentSound: true,
      ),
    );

    return _plugin.show(
      id: _nextId++,
      title: '接近通知',
      body: '${friend.username} さんが近くにいます',
      notificationDetails: details,
    );
  }
}
