import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// 小さな文字つきの四角いボタン。「戻る」「決定」「申請」で共通して使う。
class LabelButton extends StatelessWidget {
  const LabelButton({
    super.key,
    required this.label,
    required this.color,
    required this.onPressed,
    this.width = 54,
    this.height = 37,
    this.fontSize = 14,
    this.weight = ZenFontWeight.bold,
  });

  final String label;
  final Color color;
  final VoidCallback? onPressed;
  final double width;
  final double height;
  final double fontSize;
  final ZenFontWeight weight;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onPressed,
      child: Container(
        width: width,
        height: height,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: color,
          borderRadius: BorderRadius.circular(5),
        ),
        child: Text(
          label,
          style: zenFont(weight, size: fontSize, color: Colors.white),
        ),
      ),
    );
  }
}

/// 赤い「戻る」ボタン。
class BackButtonLabel extends StatelessWidget {
  const BackButtonLabel({super.key, required this.onPressed});

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return LabelButton(
      label: '戻る',
      color: AppColors.meechaRed,
      onPressed: onPressed,
    );
  }
}

/// 緑の「決定」ボタン。
class NextButtonLabel extends StatelessWidget {
  const NextButtonLabel({super.key, required this.onPressed});

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return LabelButton(
      label: '決定',
      color: AppColors.main,
      onPressed: onPressed,
    );
  }
}

/// フレンド申請の「申請」ボタン。申請済みなら灰色にして押せなくする。
class RequestButton extends StatelessWidget {
  const RequestButton({
    super.key,
    required this.onPressed,
    this.isRequested = false,
  });

  final VoidCallback onPressed;
  final bool isRequested;

  @override
  Widget build(BuildContext context) {
    return LabelButton(
      label: isRequested ? '申請済み' : '申請',
      color: isRequested ? AppColors.formFont : AppColors.main,
      onPressed: isRequested ? null : onPressed,
      width: isRequested ? 56 : 44,
      height: 22,
      fontSize: 12,
      weight: ZenFontWeight.medium,
    );
  }
}

/// 丸いアイコンボタン（承認の✓、拒否・削除の×）。
class CircleIconButton extends StatelessWidget {
  const CircleIconButton({
    super.key,
    required this.icon,
    required this.backgroundColor,
    required this.iconColor,
    required this.onPressed,
    this.tooltip,
  });

  final IconData icon;
  final Color backgroundColor;
  final Color iconColor;
  final VoidCallback onPressed;

  /// 長押しで表示される説明（読み上げにも使われる）。
  final String? tooltip;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: tooltip,
      child: GestureDetector(
        onTap: onPressed,
        child: Container(
          width: 24,
          height: 24,
          decoration: BoxDecoration(
            color: backgroundColor,
            shape: BoxShape.circle,
          ),
          child: Icon(icon, size: 12, color: iconColor),
        ),
      ),
    );
  }
}

/// 承認（✓）ボタン。
class YesButton extends StatelessWidget {
  const YesButton({super.key, required this.onPressed});

  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return CircleIconButton(
      icon: Icons.check,
      backgroundColor: AppColors.bg,
      iconColor: AppColors.main,
      onPressed: onPressed,
      tooltip: '承認',
    );
  }
}

/// 拒否・取り消し・削除（×）ボタン。
class NoButton extends StatelessWidget {
  const NoButton({super.key, required this.onPressed, this.tooltip = '削除'});

  final VoidCallback onPressed;
  final String tooltip;

  @override
  Widget build(BuildContext context) {
    return CircleIconButton(
      icon: Icons.close,
      backgroundColor: AppColors.redBg,
      iconColor: AppColors.meechaRed,
      onPressed: onPressed,
      tooltip: tooltip,
    );
  }
}
