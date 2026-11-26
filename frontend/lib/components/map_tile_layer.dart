import 'package:flutter_map/flutter_map.dart';
import 'package:material_ui/material_ui.dart';

import '../config/app_text_styles.dart';

/// 地図の背景（OpenStreetMap のタイル）と、出典の表示。API キーは不要。
/// 旧アプリの MapKit の代わりに使う。
class MapTileLayer extends StatelessWidget {
  const MapTileLayer({super.key});

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        TileLayer(
          urlTemplate: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
          // OpenStreetMap の利用規約で、アプリを識別できる名前の指定が必要。
          userAgentPackageName: 'com.meecha.meecha',
        ),
        // OpenStreetMap の利用規約で、出典の表示が必要。下のタブバーに隠れない高さに置く。
        Align(
          alignment: Alignment.bottomLeft,
          child: Padding(
            padding: const EdgeInsets.only(left: 8, bottom: 110),
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 2),
              color: const Color(0xB3FFFFFF),
              child: Text(
                '© OpenStreetMap contributors',
                style: zenFont(ZenFontWeight.regular, size: 9),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
