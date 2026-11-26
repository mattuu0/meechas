import 'package:material_ui/material_ui.dart';

import 'app_colors.dart';

/// Zen Maru Gothic フォントの太さ。旧アプリの ZenFontWeight に対応する。
enum ZenFontWeight {
  regular(FontWeight.w400),
  medium(FontWeight.w500),
  bold(FontWeight.w700),
  black(FontWeight.w900);

  const ZenFontWeight(this.fontWeight);

  /// Flutter の FontWeight。pubspec.yaml のフォント定義の weight と対応している。
  final FontWeight fontWeight;
}

/// 旧アプリの `.zenFont(...)` に相当する、テキストスタイルを作る関数。
TextStyle zenFont(
  ZenFontWeight weight, {
  required double size,
  Color color = AppColors.font,
}) {
  return TextStyle(
    fontFamily: 'ZenMaruGothic',
    fontWeight: weight.fontWeight,
    fontSize: size,
    color: color,
  );
}
