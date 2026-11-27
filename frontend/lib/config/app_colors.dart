import 'package:material_ui/material_ui.dart';

/// アプリで使う色。旧アプリ（Assets.xcassets の colorset）と同じ値。
class AppColors {
  const AppColors._();

  /// 背景色。
  static const Color bg = Color(0xFFF6FFFC);

  /// メインカラー（緑）。
  static const Color main = Color(0xFF00B292);

  /// 文字色。
  static const Color font = Color(0xFF384258);

  /// アイコン色（濃い緑）。
  static const Color icon = Color(0xFF006F5B);

  /// 入力欄の背景色。
  static const Color formBg = Color(0xFFF3F3F3);

  /// 入力欄・カードの枠線の色。
  static const Color formBorder = Color(0xFFE2E1E5);

  /// 入力欄の補助文字の色。
  static const Color formFont = Color(0xFFD2D2D2);

  /// 入力欄のアイコンの色。
  static const Color formIcon = Color(0xFF8B8B8B);

  /// 灰色。
  static const Color meechaGray = Color(0xFFBDBCC1);

  /// 選択中のピン・範囲の色。
  static const Color selected = Color(0xFFF5A623);

  /// 赤（削除・戻るなど）。
  static const Color meechaRed = Color(0xFFDD5E60);

  /// 赤いボタンの背景色。
  static const Color redBg = Color(0xFFFAEFEF);
}
