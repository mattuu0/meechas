import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// フォームの下などに表示する、エラーやお知らせの文字。
class MessageText extends StatelessWidget {
  const MessageText(this.message, {super.key, this.isError = true});

  final String message;

  /// true ならエラー（赤）、false ならお知らせ（緑）。
  final bool isError;

  @override
  Widget build(BuildContext context) {
    return Text(
      message,
      textAlign: TextAlign.center,
      style: zenFont(
        ZenFontWeight.medium,
        size: 12,
        color: isError ? AppColors.meechaRed : AppColors.main,
      ),
    );
  }
}

/// 操作の結果（エラー）を、画面の下にスナックバーで知らせる。
void showMessage(BuildContext context, String message) {
  ScaffoldMessenger.of(context)
    ..hideCurrentSnackBar()
    ..showSnackBar(
      SnackBar(
        content: Text(
          message,
          style: zenFont(ZenFontWeight.medium, size: 12, color: Colors.white),
        ),
        backgroundColor: AppColors.font,
        behavior: SnackBarBehavior.floating,
      ),
    );
}
