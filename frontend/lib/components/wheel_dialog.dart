import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import 'app_buttons.dart';

/// 半径（メートル）をホイールで選ぶダイアログ。
/// 旧アプリの DistanceDialog と PrivateDailog に相当する（見た目と選択肢は共通）。
class WheelDialog extends StatefulWidget {
  const WheelDialog({
    super.key,
    required this.title,
    required this.options,
    required this.initialValue,
    required this.onCancel,
    required this.onConfirm,
  });

  /// ダイアログの見出し。
  final String title;

  /// 選べる値（メートル）。
  final List<int> options;

  /// 最初に選択しておく値。options にない場合は先頭を選ぶ。
  final int initialValue;

  /// 「戻る」、または背景をタップしたときの処理。
  final VoidCallback onCancel;

  /// 「決定」を押したときの処理。選んだ値を受け取る。
  final ValueChanged<int> onConfirm;

  @override
  State<WheelDialog> createState() => _WheelDialogState();
}

class _WheelDialogState extends State<WheelDialog> {
  late int _selectedIndex;
  late final FixedExtentScrollController _scrollController;

  @override
  void initState() {
    super.initState();
    final index = widget.options.indexOf(widget.initialValue);
    _selectedIndex = index < 0 ? 0 : index;
    _scrollController = FixedExtentScrollController(
      initialItem: _selectedIndex,
    );
  }

  @override
  void dispose() {
    _scrollController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        // 背景の暗い膜。タップするとダイアログを閉じる。
        Positioned.fill(
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: widget.onCancel,
            child: const ColoredBox(color: Color(0x80000000)),
          ),
        ),
        Center(
          child: Container(
            width: 250,
            height: 380,
            padding: const EdgeInsets.fromLTRB(24, 24, 24, 24),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: AppColors.main, width: 1.5),
            ),
            child: Column(
              children: [
                Text(
                  widget.title,
                  style: zenFont(ZenFontWeight.medium, size: 12),
                ),
                const SizedBox(height: 16),
                Expanded(child: _buildWheel()),
                const SizedBox(height: 16),
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    BackButtonLabel(onPressed: widget.onCancel),
                    NextButtonLabel(
                      onPressed: () =>
                          widget.onConfirm(widget.options[_selectedIndex]),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  /// 値を縦に並べたホイール。中央の値が選択中。
  Widget _buildWheel() {
    return Stack(
      alignment: Alignment.center,
      children: [
        // 選択中の行を示す帯。
        Container(
          height: 36,
          decoration: BoxDecoration(
            color: AppColors.bg,
            borderRadius: BorderRadius.circular(8),
          ),
        ),
        ListWheelScrollView.useDelegate(
          controller: _scrollController,
          itemExtent: 36,
          perspective: 0.004,
          physics: const FixedExtentScrollPhysics(),
          onSelectedItemChanged: (index) =>
              setState(() => _selectedIndex = index),
          childDelegate: ListWheelChildListDelegate(
            children: [
              for (final option in widget.options)
                Center(
                  child: Text(
                    '$option',
                    style: zenFont(ZenFontWeight.medium, size: 16),
                  ),
                ),
            ],
          ),
        ),
      ],
    );
  }
}
