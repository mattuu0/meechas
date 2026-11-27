import 'package:material_ui/material_ui.dart';

import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import 'app_buttons.dart';
import 'message_text.dart';

/// 入力欄 1 つ分の定義。
class FormDialogField {
  const FormDialogField({
    required this.label,
    this.obscure = false,
    this.keyboardType,
    this.initialValue = '',
  });

  final String label;

  /// true なら入力を伏せ字にする（パスワード用）。
  final bool obscure;
  final TextInputType? keyboardType;
  final String initialValue;
}

/// 入力欄つきのダイアログを開く。
///
/// [onSubmit] には入力値（[fields] と同じ順）を渡す。エラーメッセージを返すとダイアログ内に表示し、
/// null を返すと閉じる。閉じたあとは、成功したかどうか（true）を返す。
Future<bool> showFormDialog(
  BuildContext context, {
  required String title,
  required List<FormDialogField> fields,
  required Future<String?> Function(List<String> values) onSubmit,
  String? description,
  String submitLabel = '決定',
}) async {
  final result = await showDialog<bool>(
    context: context,
    barrierDismissible: false,
    builder: (_) => _FormDialog(
      title: title,
      description: description,
      fields: fields,
      submitLabel: submitLabel,
      onSubmit: onSubmit,
    ),
  );
  return result ?? false;
}

class _FormDialog extends StatefulWidget {
  const _FormDialog({
    required this.title,
    required this.fields,
    required this.submitLabel,
    required this.onSubmit,
    this.description,
  });

  final String title;
  final String? description;
  final List<FormDialogField> fields;
  final String submitLabel;
  final Future<String?> Function(List<String> values) onSubmit;

  @override
  State<_FormDialog> createState() => _FormDialogState();
}

class _FormDialogState extends State<_FormDialog> {
  late final List<TextEditingController> _controllers = [
    for (final field in widget.fields)
      TextEditingController(text: field.initialValue),
  ];
  String? _error;
  bool _isBusy = false;

  @override
  void dispose() {
    for (final controller in _controllers) {
      controller.dispose();
    }
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _isBusy = true;
      _error = null;
    });
    final error = await widget.onSubmit([
      for (final controller in _controllers) controller.text,
    ]);
    if (!mounted) {
      return;
    }
    if (error == null) {
      Navigator.of(context).pop(true);
    } else {
      setState(() {
        _isBusy = false;
        _error = error;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Dialog(
      backgroundColor: AppColors.bg,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(8),
        side: const BorderSide(color: AppColors.main),
      ),
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(widget.title, style: zenFont(ZenFontWeight.bold, size: 16)),
            if (widget.description != null) ...[
              const SizedBox(height: 8),
              Text(
                widget.description!,
                textAlign: TextAlign.center,
                style: zenFont(
                  ZenFontWeight.regular,
                  size: 11,
                  color: AppColors.formIcon,
                ),
              ),
            ],
            const SizedBox(height: 16),
            for (var i = 0; i < widget.fields.length; i++) ...[
              TextField(
                key: Key('form_dialog_field_$i'),
                controller: _controllers[i],
                obscureText: widget.fields[i].obscure,
                keyboardType: widget.fields[i].keyboardType,
                autocorrect: false,
                enableSuggestions: !widget.fields[i].obscure,
                style: zenFont(ZenFontWeight.regular, size: 14),
                decoration: InputDecoration(
                  hintText: widget.fields[i].label,
                  hintStyle: zenFont(
                    ZenFontWeight.regular,
                    size: 12,
                    color: AppColors.formIcon,
                  ),
                  filled: true,
                  fillColor: Colors.white,
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(5),
                    borderSide: const BorderSide(color: AppColors.main),
                  ),
                  enabledBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(5),
                    borderSide: const BorderSide(color: AppColors.main),
                  ),
                ),
              ),
              const SizedBox(height: 12),
            ],
            if (_error != null) ...[
              MessageText(_error!),
              const SizedBox(height: 12),
            ],
            Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                LabelButton(
                  label: '戻る',
                  color: AppColors.meechaRed,
                  onPressed: _isBusy
                      ? null
                      : () => Navigator.of(context).pop(false),
                ),
                const SizedBox(width: 16),
                LabelButton(
                  key: const Key('form_dialog_submit'),
                  label: _isBusy ? '...' : widget.submitLabel,
                  color: AppColors.main,
                  onPressed: _isBusy ? null : _submit,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
