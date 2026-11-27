import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../components/app_buttons.dart';

/// 起動時にエラーが起きたときの画面。
class ErrorView extends StatelessWidget {
  const ErrorView({super.key, this.message, this.onRetry});

  /// 原因のメッセージ。
  final String? message;

  /// 「再読み込み」を押したときの処理。
  final VoidCallback? onRetry;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.bg,
      body: Center(
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 32),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(
                Icons.warning_amber_rounded,
                size: 40,
                color: AppColors.meechaRed,
              ),
              const SizedBox(height: 16),
              Text(
                'エラーが発生しました',
                style: zenFont(ZenFontWeight.medium, size: 16),
              ),
              if (message != null) ...[
                const SizedBox(height: 8),
                Text(
                  message!,
                  textAlign: TextAlign.center,
                  style: zenFont(
                    ZenFontWeight.regular,
                    size: 12,
                    color: AppColors.formIcon,
                  ),
                ),
              ],
              if (onRetry != null) ...[
                const SizedBox(height: 24),
                LabelButton(
                  label: '再読み込み',
                  color: AppColors.main,
                  onPressed: onRetry,
                  width: 100,
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
