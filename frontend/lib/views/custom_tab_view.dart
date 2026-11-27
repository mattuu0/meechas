import 'package:material_ui/material_ui.dart';

import '../components/header.dart';
import '../components/svg_icon.dart';
import '../config/app_colors.dart';
import 'friend_view.dart';
import 'map_view.dart';
import 'setting_view.dart';

/// ログイン後のメイン画面。下のタブで「フレンド」「マップ」「設定」を切り替える。
class CustomTabView extends StatefulWidget {
  const CustomTabView({super.key});

  @override
  State<CustomTabView> createState() => _CustomTabViewState();
}

class _CustomTabViewState extends State<CustomTabView> {
  /// タブのアイコン（通常時と、選択中）。
  static const List<String> _tabIcons = ['users', 'map_pin', 'user_circle'];
  static const List<String> _selectedTabIcons = [
    'users_fill',
    'map_pin_fill',
    'user_circle_fill',
  ];

  /// 選択中のタブ。最初はマップ。
  int _selectedIndex = 1;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: AppColors.bg,
      body: Stack(
        children: [
          Positioned.fill(child: _buildBody()),
          const Align(alignment: Alignment.topCenter, child: Header()),
          Align(
            alignment: Alignment.bottomCenter,
            child: _buildTabBar(context),
          ),
        ],
      ),
    );
  }

  Widget _buildBody() {
    switch (_selectedIndex) {
      case 0:
        return const FriendView();
      case 2:
        return const SettingView();
      default:
        return const MapView();
    }
  }

  /// 下のタブバー。
  Widget _buildTabBar(BuildContext context) {
    final bottomPadding = MediaQuery.paddingOf(context).bottom;
    return Padding(
      padding: EdgeInsets.only(bottom: bottomPadding + 12),
      child: SizedBox(
        width: 360,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceAround,
          children: [
            for (var index = 0; index < _tabIcons.length; index++)
              GestureDetector(
                key: Key('tab_$index'),
                behavior: HitTestBehavior.opaque,
                onTap: () => setState(() => _selectedIndex = index),
                child: Padding(
                  padding: const EdgeInsets.all(8),
                  child: SvgIcon(
                    _selectedIndex == index
                        ? _selectedTabIcons[index]
                        : _tabIcons[index],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
