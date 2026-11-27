import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/app_toggle.dart';
import '../components/form_dialog.dart';
import '../components/icon_picker_dialog.dart';
import '../components/message_text.dart';
import '../components/user_avatar.dart';
import '../components/wheel_dialog.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/session_controller.dart';
import '../controller/setting_controller.dart';
import 'private_range_view.dart';

/// 設定画面。アカウント情報、プライベート範囲、通知する距離、通知設定、ログアウト。
class SettingView extends StatefulWidget {
  const SettingView({super.key});

  @override
  State<SettingView> createState() => _SettingViewState();
}

class _SettingViewState extends State<SettingView> {
  /// プライベート範囲の編集画面を表示しているか。
  bool _isPrivateRangeOpen = false;

  /// 通知する距離のダイアログを表示しているか。
  bool _isDistanceDialogOpen = false;

  @override
  void initState() {
    super.initState();
    // 画面を開いたときに、通知距離を読み込む。
    WidgetsBinding.instance.addPostFrameCallback(
      (_) => context.read<SettingController>().load(),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_isPrivateRangeOpen) {
      return PrivateRangeView(
        onClose: () => setState(() => _isPrivateRangeOpen = false),
      );
    }

    final settings = context.watch<SettingController>();
    final session = context.watch<SessionController>();
    final topPadding = MediaQuery.paddingOf(context).top;

    return Stack(
      children: [
        SingleChildScrollView(
          padding: EdgeInsets.only(top: topPadding + 90, bottom: 120),
          child: Center(
            child: Column(
              children: [
                _buildAccountInfo(session),
                const SizedBox(height: 32),
                Container(width: 320, height: 1, color: AppColors.font),
                const SizedBox(height: 32),
                _buildSettingList(settings, session),
              ],
            ),
          ),
        ),
        if (_isDistanceDialogOpen)
          Positioned.fill(
            child: WheelDialog(
              title: '範囲(半径m)を設定',
              options: SettingController.radiusOptions,
              initialValue: settings.radiusMeters,
              onCancel: () => setState(() => _isDistanceDialogOpen = false),
              onConfirm: _updateRadius,
            ),
          ),
      ],
    );
  }

  /// 通知距離を更新する。成功したらダイアログを閉じ、失敗したらメッセージを出す。
  Future<void> _updateRadius(int radiusMeters) async {
    final error = await context.read<SettingController>().updateRadius(
      radiusMeters,
    );
    if (!mounted) {
      return;
    }
    if (error == null) {
      setState(() => _isDistanceDialogOpen = false);
    } else {
      showMessage(context, error);
    }
  }

  /// ユーザー名を変更する。
  Future<void> _editProfile() async {
    final session = context.read<SessionController>();
    final saved = await showFormDialog(
      context,
      title: 'プロフィール設定',
      description: '英数字とアンダースコアの 3〜20 文字',
      fields: [
        FormDialogField(
          label: 'ユーザー名',
          initialValue: session.user?.username ?? '',
        ),
      ],
      onSubmit: (values) => session.updateUsername(values[0]),
    );
    if (saved && mounted) {
      showMessage(context, 'ユーザー名を変更しました');
    }
  }

  /// アイコン（絵文字）を選んで変更する。
  Future<void> _editIcon() async {
    final session = context.read<SessionController>();
    final picked = await showIconPickerDialog(
      context,
      name: session.user?.username ?? '',
      current: session.user?.icon ?? '',
    );
    if (picked == null) {
      return;
    }
    final error = await session.updateIcon(picked);
    if (mounted) {
      showMessage(context, error ?? 'アイコンを変更しました');
    }
  }

  /// メールアドレスを変更する。確認メールのリンクを開くと確定する。
  Future<void> _changeEmail() async {
    final session = context.read<SessionController>();
    if (!await _ensurePasswordAccount(session)) {
      return;
    }
    if (!mounted) {
      return;
    }
    final saved = await showFormDialog(
      context,
      title: 'メールアドレス変更',
      description: '新しいアドレスに確認メールを送ります',
      fields: const [
        FormDialogField(
          label: '新しいメールアドレス',
          keyboardType: TextInputType.emailAddress,
        ),
        FormDialogField(label: '現在のパスワード', obscure: true),
      ],
      submitLabel: '送信',
      onSubmit: (values) {
        if (values[0].trim().isEmpty || values[1].isEmpty) {
          return Future.value('すべて入力してください');
        }
        return session.changeEmail(values[0], values[1]);
      },
    );
    if (saved && mounted) {
      showMessage(context, '確認メールを送りました。メール内のリンクを開くと変更が完了します');
    }
  }

  /// パスワードを変更する。
  Future<void> _changePassword() async {
    final session = context.read<SessionController>();
    if (!await _ensurePasswordAccount(session)) {
      return;
    }
    if (!mounted) {
      return;
    }
    final saved = await showFormDialog(
      context,
      title: 'パスワード変更',
      description: '新しいパスワードは 6 文字以上',
      fields: const [
        FormDialogField(label: '現在のパスワード', obscure: true),
        FormDialogField(label: '新しいパスワード', obscure: true),
        FormDialogField(label: '新しいパスワード（確認）', obscure: true),
      ],
      onSubmit: (values) {
        if (values[0].isEmpty || values[1].isEmpty) {
          return Future.value('すべて入力してください');
        }
        if (values[1] != values[2]) {
          return Future.value('新しいパスワードが一致しません');
        }
        return session.changePassword(values[0], values[1]);
      },
    );
    if (saved && mounted) {
      showMessage(context, 'パスワードを変更しました');
    }
  }

  /// パスワードを持たないアカウント（Google ログインのみ）では、メール・パスワードは変更できない。
  Future<bool> _ensurePasswordAccount(SessionController session) async {
    if (await session.hasPassword()) {
      return true;
    }
    if (mounted) {
      showMessage(context, 'Google でログインしているため、この操作はできません');
    }
    return false;
  }

  /// アイコンとユーザー名。
  Widget _buildAccountInfo(SessionController session) {
    final username = session.user?.username ?? '';
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        GestureDetector(
          key: const Key('avatar_button'),
          onTap: _editIcon,
          child: UserAvatar(
            name: username,
            icon: session.user?.icon ?? '',
            size: 120,
            borderColor: AppColors.main,
            borderWidth: 1,
          ),
        ),
        const SizedBox(width: 16),
        Container(
          width: 150,
          height: 45,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(5),
            border: Border.all(color: AppColors.main),
          ),
          child: Text(
            username,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: zenFont(ZenFontWeight.medium, size: 16),
          ),
        ),
      ],
    );
  }

  /// 設定項目の一覧。
  Widget _buildSettingList(
    SettingController settings,
    SessionController session,
  ) {
    return Container(
      width: 300,
      padding: const EdgeInsets.symmetric(horizontal: 15, vertical: 20),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: AppColors.main),
      ),
      child: Column(
        children: [
          _SettingRow(
            label: 'プライベート範囲',
            onTap: () => setState(() => _isPrivateRangeOpen = true),
          ),
          const SizedBox(height: 20),
          _SettingRow(
            label: '通知する距離（半径）',
            trailingText: '${settings.radiusMeters}m',
            onTap: () => setState(() => _isDistanceDialogOpen = true),
          ),
          const SizedBox(height: 20),
          Container(height: 1, color: AppColors.formBorder),
          const SizedBox(height: 20),
          _SettingRow(label: 'プロフィール設定', onTap: _editProfile),
          const SizedBox(height: 20),
          _SettingRow(label: 'メールアドレス変更', onTap: _changeEmail),
          const SizedBox(height: 20),
          _SettingRow(label: 'パスワード変更', onTap: _changePassword),
          const SizedBox(height: 20),
          AppToggle(
            label: '通知設定',
            value: settings.notificationsEnabled,
            onChanged: settings.setNotificationsEnabled,
          ),
          const SizedBox(height: 20),
          Align(
            alignment: Alignment.centerLeft,
            child: GestureDetector(
              key: const Key('logout_button'),
              onTap: session.signOut,
              child: Text(
                'ログアウト',
                style: zenFont(
                  ZenFontWeight.medium,
                  size: 14,
                  color: AppColors.meechaRed,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// 設定項目 1 行分。右端に「>」を表示する。
class _SettingRow extends StatelessWidget {
  const _SettingRow({required this.label, this.trailingText, this.onTap});

  final String label;

  /// 右側に表示する現在の値。
  final String? trailingText;

  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: onTap,
      child: Row(
        children: [
          Text(label, style: zenFont(ZenFontWeight.medium, size: 14)),
          const Spacer(),
          if (trailingText != null) ...[
            Text(
              trailingText!,
              style: zenFont(
                ZenFontWeight.regular,
                size: 12,
                color: AppColors.formIcon,
              ),
            ),
            const SizedBox(width: 8),
          ],
          const Icon(Icons.chevron_right, size: 16, color: AppColors.formIcon),
        ],
      ),
    );
  }
}
