import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import 'user_avatar.dart';

/// 選べるアイコンの絵文字。
const iconChoices = <String>[
  '😀',
  '😎',
  '🥳',
  '😴',
  '🤖',
  '👻',
  '🐱',
  '🐶',
  '🐰',
  '🦊',
  '🐻',
  '🐼',
  '🐧',
  '🐸',
  '🦁',
  '🐯',
  '🐙',
  '🦄',
  '🐢',
  '🦉',
  '🌸',
  '🌻',
  '🍀',
  '🌈',
  '⭐',
  '🔥',
  '⚡',
  '🍎',
  '🍕',
  '🍣',
  '🍩',
  '☕',
  '⚽',
  '🎸',
  '🎮',
  '🚀',
  '🚗',
  '🚲',
  '🏠',
  '💎',
]; // dart format ignore

/// アイコンを選ぶダイアログ。選んだ絵文字を返す。
///
/// 「なし」を選ぶと空文字を返す（ユーザー名の頭文字に戻る）。キャンセルなら null。
Future<String?> showIconPickerDialog(
  BuildContext context, {
  required String name,
  required String current,
}) {
  return showDialog<String>(
    context: context,
    builder: (context) => Dialog(
      backgroundColor: Colors.white,
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text('アイコンを選ぶ', style: zenFont(ZenFontWeight.bold, size: 16)),
            const SizedBox(height: 16),
            Flexible(
              child: SingleChildScrollView(
                child: Wrap(
                  alignment: WrapAlignment.center,
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    // 絵文字を外して、ユーザー名の頭文字に戻す。
                    GestureDetector(
                      key: const Key('icon_choice_none'),
                      onTap: () => Navigator.of(context).pop(''),
                      child: UserAvatar(
                        name: name,
                        size: 44,
                        borderColor: current.isEmpty
                            ? AppColors.main
                            : AppColors.formBorder,
                        borderWidth: current.isEmpty ? 2.5 : 1.5,
                      ),
                    ),
                    for (final emoji in iconChoices)
                      GestureDetector(
                        key: Key('icon_choice_$emoji'),
                        onTap: () => Navigator.of(context).pop(emoji),
                        child: UserAvatar(
                          name: name,
                          icon: emoji,
                          size: 44,
                          borderColor: emoji == current
                              ? AppColors.main
                              : AppColors.formBorder,
                          borderWidth: emoji == current ? 2.5 : 1.5,
                        ),
                      ),
                  ],
                ),
              ),
            ),
            const SizedBox(height: 12),
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: const Text('キャンセル'),
            ),
          ],
        ),
      ),
    ),
  );
}
