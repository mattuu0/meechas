import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';

/// 画面の上端と下端を、背景色へぼかして、ロゴやタブバーを見やすくする。
/// 旧アプリの `headerBg` と `gradient`（フッター背景）に相当する。
class GradientOverlays extends StatelessWidget {
  const GradientOverlays({super.key});

  @override
  Widget build(BuildContext context) {
    return const IgnorePointer(
      child: Column(
        children: [
          _FadeBox(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [AppColors.bg, Color(0x00F6FFFC)],
          ),
          Spacer(),
          _FadeBox(
            begin: Alignment.topCenter,
            end: Alignment.bottomCenter,
            colors: [Color(0x00F6FFFC), AppColors.bg],
          ),
        ],
      ),
    );
  }
}

class _FadeBox extends StatelessWidget {
  const _FadeBox({
    required this.begin,
    required this.end,
    required this.colors,
  });

  final Alignment begin;
  final Alignment end;
  final List<Color> colors;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 130,
      decoration: BoxDecoration(
        gradient: LinearGradient(begin: begin, end: end, colors: colors),
      ),
    );
  }
}
