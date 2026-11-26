import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// 起動時の読み込み中の画面。
class LoadingView extends StatelessWidget {
  const LoadingView({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.bg,
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const CircularProgressIndicator(color: AppColors.main),
            const SizedBox(height: 16),
            Text('読み込み中...', style: zenFont(ZenFontWeight.medium, size: 14)),
          ],
        ),
      ),
    );
  }
}
