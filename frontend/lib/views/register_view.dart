import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/app_buttons.dart';
import '../components/message_text.dart';
import '../components/svg_icon.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/session_controller.dart';

/// 初回ログイン後に、ユーザー名を登録する画面。
///
/// 旧アプリでは、ユーザー名は外部のログイン画面で決まっていたため、この画面はなかった。
/// 新しい backend ではアプリ内でユーザー名を登録する必要があるため、追加した。
class RegisterView extends StatefulWidget {
  const RegisterView({super.key});

  @override
  State<RegisterView> createState() => _RegisterViewState();
}

class _RegisterViewState extends State<RegisterView> {
  final TextEditingController _usernameController = TextEditingController();

  @override
  void dispose() {
    _usernameController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<SessionController>();
    final errorMessage = session.errorMessage;

    return Scaffold(
      backgroundColor: AppColors.bg,
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 300),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  const SvgIcon('meecha_logo'),
                  const SizedBox(height: 64),
                  Text(
                    'ユーザー名を決めましょう',
                    style: zenFont(ZenFontWeight.bold, size: 16),
                  ),
                  const SizedBox(height: 8),
                  Text(
                    'フレンドがあなたを探すときに使います\n英数字とアンダースコアの 3〜20 文字',
                    textAlign: TextAlign.center,
                    style: zenFont(
                      ZenFontWeight.regular,
                      size: 11,
                      color: AppColors.formIcon,
                    ),
                  ),
                  const SizedBox(height: 24),
                  TextField(
                    key: const Key('register_username'),
                    controller: _usernameController,
                    autocorrect: false,
                    maxLength: 20,
                    style: zenFont(ZenFontWeight.regular, size: 14),
                    decoration: InputDecoration(
                      hintText: 'ユーザー名',
                      hintStyle: zenFont(
                        ZenFontWeight.regular,
                        size: 12,
                        color: AppColors.formFont,
                      ),
                      filled: true,
                      fillColor: Colors.white,
                      counterText: '',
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
                  if (errorMessage != null) ...[
                    const SizedBox(height: 16),
                    MessageText(errorMessage),
                  ],
                  const SizedBox(height: 32),
                  LabelButton(
                    key: const Key('register_button'),
                    label: session.isBusy ? '登録中...' : '登録',
                    color: AppColors.main,
                    width: 95,
                    height: 45,
                    fontSize: 16,
                    onPressed: session.isBusy
                        ? null
                        : () =>
                              session.registerProfile(_usernameController.text),
                  ),
                  const SizedBox(height: 24),
                  GestureDetector(
                    key: const Key('register_sign_out'),
                    onTap: session.signOut,
                    child: Text(
                      '別のアカウントでログイン',
                      style: zenFont(
                        ZenFontWeight.medium,
                        size: 12,
                        color: AppColors.formIcon,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
