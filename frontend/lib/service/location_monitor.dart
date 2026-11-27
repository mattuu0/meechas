import 'dart:async';

import 'package:flutter/foundation.dart';

import '../model/nearby_friend.dart';
import '../repository/location_repository.dart';
import 'location_diff_detector.dart';
import 'location_provider.dart';
import 'notification_service.dart';

/// 端末の位置を監視し、一定間隔で backend に送って、近くのフレンドを受け取る。
/// 旧アプリの GlobalLocationMonitor に相当する。
///
/// 新しいフレンドが近くに来たときは、通知を出す。
class LocationMonitor {
  LocationMonitor({
    required this._provider,
    required this._repository,
    required this._notificationService,
    required this._interval,
    LocationDiffDetector? detector,
    bool Function()? isNotificationEnabled,
  }) : _detector = detector ?? LocationDiffDetector(),
       _isNotificationEnabled = isNotificationEnabled ?? (() => true);

  final LocationProvider _provider;
  final LocationRepository _repository;
  final NotificationService _notificationService;
  final Duration _interval;
  final LocationDiffDetector _detector;

  /// 通知を出してよいか（設定の「通知設定」のオン・オフ）。
  final bool Function() _isNotificationEnabled;

  /// 端末の最新の現在地。まだ取得できていなければ null。画面（地図）が購読する。
  final ValueNotifier<GeoPoint?> location = ValueNotifier<GeoPoint?>(null);

  final StreamController<LocationResult> _resultController =
      StreamController<LocationResult>.broadcast();

  StreamSubscription<GeoPoint>? _positionSubscription;
  Timer? _timer;

  /// 送信の最中かどうか。前の送信が終わる前に次を送らないようにする。
  bool _isPosting = false;

  bool get isMonitoring => _timer != null;

  /// backend から受け取った、近くのフレンドの結果。
  Stream<LocationResult> get results => _resultController.stream;

  /// 監視を開始する。すでに開始していれば何もしない。
  Future<void> start() async {
    if (isMonitoring) {
      return;
    }
    if (!await _provider.requestPermission()) {
      debugPrint('位置情報の許可が得られなかったので、監視を開始できません');
      return;
    }

    _positionSubscription = _provider.positionStream().listen(
      (point) => location.value = point,
      onError: (Object error) => debugPrint('位置情報の取得に失敗しました: $error'),
    );
    _timer = Timer.periodic(_interval, (_) => _postCurrentLocation());
    unawaited(_seedLocation());
  }

  /// 最初の現在地を取得して、すぐ地図に出せるようにする。
  /// 位置の更新（positionStream）は、一定距離動くまで流れないことがあるため。
  Future<void> _seedLocation() async {
    final point = await _provider.currentPosition();
    // 取得している間に、停止されたり、更新が先に届いたりしていたら、何もしない。
    if (point != null && isMonitoring && location.value == null) {
      location.value = point;
    }
  }

  /// 監視を停止する。
  Future<void> stop() async {
    // 状態の初期化は、await の前にすべて済ませる。
    // 後回しにすると、停止の直後に start が呼ばれたとき、新しく作った購読まで壊してしまう。
    _timer?.cancel();
    _timer = null;
    final subscription = _positionSubscription;
    _positionSubscription = null;
    location.value = null;
    _detector.reset();

    await subscription?.cancel();
  }

  /// 監視を止め、保持しているリソースを解放する。
  Future<void> dispose() async {
    await stop();
    await _resultController.close();
    location.dispose();
  }

  /// 現在地を backend に送り、結果を処理する。
  Future<void> _postCurrentLocation() async {
    final current = location.value;
    if (current == null || _isPosting) {
      return;
    }

    _isPosting = true;
    try {
      final result = await _repository.post(
        current.latitude,
        current.longitude,
      );

      final addedFriends = _detector.detectAdded(result);
      if (_isNotificationEnabled()) {
        for (final friend in addedFriends) {
          await _notificationService.notifyNearbyFriend(friend);
        }
      }

      if (!_resultController.isClosed) {
        _resultController.add(result);
      }
    } on Exception catch (error) {
      // 一時的な通信エラーは、次の送信でやり直すので無視する。
      debugPrint('位置情報の更新に失敗しました: $error');
    } finally {
      _isPosting = false;
    }
  }
}
