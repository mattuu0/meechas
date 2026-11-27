import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';

/// フレンド画面の、「フレンド / 承認前 / 申請中」のタブと、その下の枠。
/// 旧アプリの FriendTabTop に相当する。
class FriendTabFrame extends StatelessWidget {
  const FriendTabFrame({
    super.key,
    required this.selectedIndex,
    required this.onSelected,
    required this.child,
  });

  /// タブの名前。
  static const List<String> tabLabels = ['フレンド', '承認前', '申請中'];

  final int selectedIndex;
  final ValueChanged<int> onSelected;

  /// 枠の中に表示する一覧。
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: 322,
      child: Column(
        children: [
          _buildTabs(),
          Expanded(
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.only(top: 10),
              decoration: const BoxDecoration(
                color: Colors.white,
                border: Border(
                  left: BorderSide(color: AppColors.main),
                  right: BorderSide(color: AppColors.main),
                  bottom: BorderSide(color: AppColors.main),
                ),
                borderRadius: BorderRadius.vertical(
                  bottom: Radius.circular(16),
                ),
              ),
              child: child,
            ),
          ),
        ],
      ),
    );
  }

  /// 上のタブの並び。選択中のタブだけ白く、上の角が丸い。
  Widget _buildTabs() {
    return Container(
      height: 44,
      decoration: const BoxDecoration(
        color: AppColors.main,
        borderRadius: BorderRadius.vertical(top: Radius.circular(11)),
      ),
      padding: const EdgeInsets.only(left: 1, right: 1, top: 4),
      child: Row(
        children: [
          for (var index = 0; index < tabLabels.length; index++)
            Expanded(
              child: GestureDetector(
                behavior: HitTestBehavior.opaque,
                onTap: () => onSelected(index),
                child: Container(
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: selectedIndex == index
                        ? Colors.white
                        : Colors.transparent,
                    borderRadius: const BorderRadius.vertical(
                      top: Radius.circular(10),
                    ),
                  ),
                  child: Text(
                    tabLabels[index],
                    style: zenFont(
                      ZenFontWeight.bold,
                      size: 14,
                      color: selectedIndex == index
                          ? AppColors.font
                          : Colors.white,
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
