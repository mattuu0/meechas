import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// ユーザーのアイコン。
///
/// 本人が選んだ絵文字を丸いアイコンに表示する。未設定なら、ユーザー名の頭文字を表示する。
class UserAvatar extends StatelessWidget {
  const UserAvatar({
    super.key,
    required this.name,
    this.icon = '',
    this.size = 55,
    this.borderColor = AppColors.formBorder,
    this.borderWidth = 1.5,
  });

  final String name;

  /// アイコンの絵文字。空ならユーザー名の頭文字を表示する。
  final String icon;
  final double size;
  final Color borderColor;
  final double borderWidth;

  @override
  Widget build(BuildContext context) {
    // 名前の最初の 1 文字（絵文字などの複数コード単位の文字も壊さない）。
    final initial = icon.isNotEmpty
        ? icon
        : name.isEmpty
        ? '?'
        : String.fromCharCode(name.runes.first).toUpperCase();

    return Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: AppColors.formBg,
        shape: BoxShape.circle,
        border: Border.all(color: borderColor, width: borderWidth),
      ),
      child: Text(
        initial,
        style: zenFont(
          ZenFontWeight.bold,
          size: size * 0.4,
          color: AppColors.main,
        ),
      ),
    );
  }
}
