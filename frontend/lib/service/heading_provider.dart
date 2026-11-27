import 'package:flutter_compass/flutter_compass.dart';

/// 端末が向いている方角（北を 0 とした時計回りの度数）を提供する。
///
/// 地図の自分の矢印を、向いている方向に回すために使う。
/// コンパスのセンサーがない端末では、何も流れない。
/// テストでは偽物に差し替える。
abstract class HeadingProvider {
  /// 向いている方角（度）。取れないときは null。
  Stream<double?> headings();
}

/// flutter_compass（端末の地磁気・加速度センサー）を使った実装。
class CompassHeadingProvider implements HeadingProvider {
  @override
  Stream<double?> headings() {
    final events = FlutterCompass.events;
    if (events == null) {
      return const Stream.empty();
    }
    return events.map((event) => event.heading);
  }
}
