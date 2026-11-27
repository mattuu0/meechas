import 'dart:math' as math;

import 'package:material_ui/material_ui.dart';

/// 地図に表示する、自分の現在地の印。Google マップのように、向いている方向を指す。
///
/// [heading] は北を 0 とした時計回りの度数。null（方角が分からない）のときは、方向なしの青い丸だけを出す。
class UserLocationMarker extends StatelessWidget {
  const UserLocationMarker({super.key, this.heading});

  /// マーカーの大きさ（正方形の一辺）。
  static const double size = 64;

  /// 印の色（Google マップの青）。
  static const Color color = Color(0xFF4285F4);

  final double? heading;

  @override
  Widget build(BuildContext context) {
    final heading = this.heading;
    return SizedBox(
      width: size,
      height: size,
      child: Stack(
        alignment: Alignment.center,
        children: [
          if (heading != null)
            Transform.rotate(
              angle: heading * math.pi / 180,
              child: CustomPaint(
                key: const Key('user_heading_cone'),
                size: const Size(size, size),
                painter: _HeadingConePainter(),
              ),
            ),
          // 白い縁つきの青い丸。
          Container(
            width: 20,
            height: 20,
            decoration: BoxDecoration(
              color: color,
              shape: BoxShape.circle,
              border: Border.all(color: Colors.white, width: 3),
              boxShadow: const [
                BoxShadow(color: Color(0x44000000), blurRadius: 4),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// 丸の上（北）へ向かって広がる、扇形の光。回転で、向いている方向に向ける。
class _HeadingConePainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final center = size.center(Offset.zero);
    final radius = size.width / 2;
    final rect = Rect.fromCircle(center: center, radius: radius);
    // 真上を中心に、左右 35 度ずつ。
    const sweep = 70 * math.pi / 180;
    final paint = Paint()
      ..shader = RadialGradient(
        colors: [
          UserLocationMarker.color.withAlpha(0xAA),
          UserLocationMarker.color.withAlpha(0x00),
        ],
      ).createShader(rect);
    canvas.drawArc(rect, -math.pi / 2 - sweep / 2, sweep, true, paint);
  }

  @override
  bool shouldRepaint(covariant _HeadingConePainter oldDelegate) => false;
}
