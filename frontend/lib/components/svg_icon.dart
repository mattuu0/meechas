import 'package:flutter_svg/flutter_svg.dart';
import 'package:material_ui/material_ui.dart';

/// assets/images/ の SVG 画像を表示する。
class SvgIcon extends StatelessWidget {
  const SvgIcon(this.name, {super.key, this.width, this.height});

  /// 拡張子を除いたファイル名（例: `meecha_logo`）。
  final String name;
  final double? width;
  final double? height;

  @override
  Widget build(BuildContext context) {
    return SvgPicture.asset(
      'assets/images/$name.svg',
      width: width,
      height: height,
    );
  }
}
