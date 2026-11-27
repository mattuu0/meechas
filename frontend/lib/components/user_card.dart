import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import 'user_avatar.dart';

/// フレンド・承認前・申請中・検索結果の一覧で共通して使う、ユーザー 1 人分のカード。
/// 旧アプリの FriendCard / ApprovalCard / RequestCard / SearchCard に相当する。
class UserCard extends StatelessWidget {
  const UserCard({
    super.key,
    required this.name,
    required this.actions,
    this.borderColor = AppColors.main,
    this.subtitle,
    this.icon = '',
  });

  /// ユーザー名。
  final String name;

  /// カードの右側に並べるボタン。
  final List<Widget> actions;

  /// カードの枠線の色。
  final Color borderColor;

  /// 名前の上に表示する補助の文字（フレンドの居場所など）。
  final String? subtitle;

  /// アイコンの絵文字。
  final String icon;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 20),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      height: 70,
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: borderColor, width: 1.5),
      ),
      child: Row(
        children: [
          UserAvatar(name: name, icon: icon, borderColor: borderColor),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (subtitle != null)
                  Row(
                    children: [
                      Container(
                        width: 8,
                        height: 8,
                        decoration: const BoxDecoration(
                          color: AppColors.formFont,
                          shape: BoxShape.circle,
                        ),
                      ),
                      const SizedBox(width: 2),
                      Text(
                        subtitle!,
                        style: zenFont(
                          ZenFontWeight.medium,
                          size: 9,
                          color: AppColors.formIcon,
                        ),
                      ),
                    ],
                  ),
                Text(
                  name,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: zenFont(ZenFontWeight.medium, size: 14),
                ),
              ],
            ),
          ),
          for (final action in actions) ...[const SizedBox(width: 8), action],
        ],
      ),
    );
  }
}
