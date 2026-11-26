import 'package:material_ui/material_ui.dart';

import 'svg_icon.dart';

/// 画面上部のロゴ。
class Header extends StatelessWidget {
  const Header({super.key});

  @override
  Widget build(BuildContext context) {
    // ステータスバー（ノッチ）の分だけ下げる。
    final topPadding = MediaQuery.paddingOf(context).top + 12;
    return Padding(
      padding: EdgeInsets.only(top: topPadding),
      child: const SvgIcon('logo_small'),
    );
  }
}
