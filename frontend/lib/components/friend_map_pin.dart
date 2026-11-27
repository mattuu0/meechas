import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import 'svg_icon.dart';
import 'user_avatar.dart';

/// 地図上のフレンドのピン。ピンの中に、フレンドのアイコン（頭文字）を重ねて表示する。
/// 旧アプリの SimpleFriendMapPinImg に相当する。
class FriendMapPin extends StatelessWidget {
  const FriendMapPin({super.key, required this.name, this.icon = ''});

  /// 地図上のピンの大きさ。
  static const double size = 50;

  final String name;
  final String icon;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: size,
      height: size,
      child: Stack(
        alignment: Alignment.topCenter,
        children: [
          const SvgIcon('friend_pin'),
          Padding(
            padding: const EdgeInsets.only(top: 2, right: 1),
            child: UserAvatar(
              name: name,
              icon: icon,
              size: 37,
              borderColor: AppColors.main,
              borderWidth: 0,
            ),
          ),
        ],
      ),
    );
  }
}
