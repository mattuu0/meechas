import 'dart:async';

import 'package:flutter/foundation.dart';

import '../model/nearby_friend.dart';
import '../service/location_monitor.dart';
import '../service/location_provider.dart';

/// 地図に表示する、近くにいるフレンドを管理する。
///
/// LocationMonitor が backend から受け取った結果を購読して、一覧を更新する。
class NearbyFriendController extends ChangeNotifier {
  NearbyFriendController(this._monitor) {
    _subscription = _monitor.results.listen(_onResult);
  }

  final LocationMonitor _monitor;
  late final StreamSubscription<LocationResult> _subscription;

  List<NearbyFriend> _friends = const [];

  /// 近くにいるフレンド。
  List<NearbyFriend> get friends => _friends;

  /// 自分の現在地。取得できるまでは null。
  ValueListenable<GeoPoint?> get userLocation => _monitor.location;

  void _onResult(LocationResult result) {
    // 近くのフレンドが 0 人になったときも、地図からピンを消すために更新する。
    _friends = result.friends;
    notifyListeners();
  }

  @override
  void dispose() {
    _subscription.cancel();
    super.dispose();
  }
}
