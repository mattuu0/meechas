import 'dart:async';

import 'package:flutter/foundation.dart';

import '../model/nearby_friend.dart';
import '../service/heading_provider.dart';
import '../service/location_monitor.dart';
import '../service/location_provider.dart';

/// 地図に表示する、近くにいるフレンドを管理する。
///
/// LocationMonitor が backend から受け取った結果を購読して、一覧を更新する。
class NearbyFriendController extends ChangeNotifier {
  NearbyFriendController(this._monitor, {HeadingProvider? headingProvider}) {
    _subscription = _monitor.results.listen(_onResult);
    _headingSubscription = headingProvider?.headings().listen(
      _onHeading,
      onError: (Object error) => debugPrint('方角の取得に失敗しました: $error'),
    );
  }

  /// 方角を更新する最小の変化（度）。細かい揺れで、画面を何度も更新しないようにする。
  static const double headingThreshold = 3;

  final LocationMonitor _monitor;
  late final StreamSubscription<LocationResult> _subscription;
  StreamSubscription<double?>? _headingSubscription;

  final ValueNotifier<double?> _heading = ValueNotifier<double?>(null);

  List<NearbyFriend> _friends = const [];

  /// 近くにいるフレンド。
  List<NearbyFriend> get friends => _friends;

  /// 自分の現在地。取得できるまでは null。
  ValueListenable<GeoPoint?> get userLocation => _monitor.location;

  /// 端末が向いている方角（北を 0 とした時計回りの度数）。分からなければ null。
  ValueListenable<double?> get heading => _heading;

  void _onHeading(double? degrees) {
    final previous = _heading.value;
    if (degrees == null || previous == null) {
      _heading.value = degrees;
      return;
    }
    // 0 度をまたぐ変化（359 → 1 など）も、正しい差で比べる。
    final difference = ((degrees - previous + 540) % 360) - 180;
    if (difference.abs() >= headingThreshold) {
      _heading.value = degrees;
    }
  }

  void _onResult(LocationResult result) {
    // 近くのフレンドが 0 人になったときも、地図からピンを消すために更新する。
    _friends = result.friends;
    notifyListeners();
  }

  @override
  void dispose() {
    _subscription.cancel();
    _headingSubscription?.cancel();
    _heading.dispose();
    super.dispose();
  }
}
