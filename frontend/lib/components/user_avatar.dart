import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// ユーザーのアイコン。
///
/// 旧アプリはサーバーの画像を表示していたが、新しい backend にはアイコン画像の
/// 仕組みがないので、ユーザー名の頭文字を丸いアイコンに表示する。
class UserAvatar extends StatelessWidget {
  const UserAvatar({
    super.key,
    required this.name,
    this.size = 55,
    this.borderColor = AppColors.formBorder,
    this.borderWidth = 1.5,
  });

  final String name;
  final double size;
  final Color borderColor;
  final double borderWidth;

  @override
  Widget build(BuildContext context) {
    // 名前の最初の 1 文字（絵文字などの複数コード単位の文字も壊さない）。
    final initial = name.isEmpty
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
