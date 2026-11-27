import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/message_text.dart';
import '../components/svg_icon.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/session_controller.dart';

/// ログイン画面。メールアドレス＋パスワード、または Google でログインする。
class LoginView extends StatefulWidget {
  const LoginView({super.key});

  @override
  State<LoginView> createState() => _LoginViewState();
}

class _LoginViewState extends State<LoginView> {
  final TextEditingController _emailController = TextEditingController();
  final TextEditingController _passwordController = TextEditingController();

  @override
  void dispose() {
    _emailController.dispose();
    _passwordController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final session = context.watch<SessionController>();
    final errorMessage = session.errorMessage;
    final noticeMessage = session.noticeMessage;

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
                  _buildField(
                    label: 'メールアドレス',
                    controller: _emailController,
                    keyboardType: TextInputType.emailAddress,
                    fieldKey: const Key('login_email'),
                  ),
                  const SizedBox(height: 32),
                  _buildField(
                    label: 'パスワード',
                    controller: _passwordController,
                    obscureText: true,
                    fieldKey: const Key('login_password'),
                  ),
                  Align(
                    alignment: Alignment.centerRight,
                    child: GestureDetector(
                      onTap: () =>
                          session.sendPasswordReset(_emailController.text),
                      child: Padding(
                        padding: const EdgeInsets.only(top: 4),
                        child: Text(
                          'パスワードを忘れた方はこちら',
                          style: zenFont(
                            ZenFontWeight.medium,
                            size: 10,
                            color: AppColors.formIcon,
                          ),
                        ),
                      ),
                    ),
                  ),
                  if (errorMessage != null) ...[
                    const SizedBox(height: 16),
                    MessageText(errorMessage),
                  ],
                  if (noticeMessage != null) ...[
                    const SizedBox(height: 16),
                    MessageText(noticeMessage, isError: false),
                  ],
                  const SizedBox(height: 40),
                  GestureDetector(
                    key: const Key('google_sign_in_button'),
                    onTap: session.isBusy ? null : session.signInWithGoogle,
                    child: const SvgIcon('google_sign_in'),
                  ),
                  const SizedBox(height: 64),
                  _buildLoginButton(session),
                  const SizedBox(height: 16),
                  GestureDetector(
                    key: const Key('sign_up_button'),
                    onTap: session.isBusy
                        ? null
                        : () => session.signUpWithEmail(
                            _emailController.text.trim(),
                            _passwordController.text,
                          ),
                    child: Text(
                      'アカウントを新規登録',
                      style: zenFont(
                        ZenFontWeight.medium,
                        size: 12,
                        color: AppColors.main,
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

  /// 「ログイン」ボタン。処理中は押せなくして、二重送信を防ぐ。
  Widget _buildLoginButton(SessionController session) {
    return GestureDetector(
      key: const Key('login_button'),
      onTap: session.isBusy
          ? null
          : () => session.signInWithEmail(
              _emailController.text.trim(),
              _passwordController.text,
            ),
      child: Container(
        width: 95,
        height: 45,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: AppColors.main,
          borderRadius: BorderRadius.circular(10),
          boxShadow: const [
            BoxShadow(
              color: Color(0x33000000),
              blurRadius: 2,
              offset: Offset(0, 4),
            ),
          ],
        ),
        child: session.isBusy
            ? const SizedBox(
                width: 20,
                height: 20,
                child: CircularProgressIndicator(
                  strokeWidth: 2,
                  color: Colors.white,
                ),
              )
            : Text(
                'ログイン',
                style: zenFont(
                  ZenFontWeight.bold,
                  size: 16,
                  color: Colors.white,
                ),
              ),
      ),
    );
  }

  /// ラベル付きの入力欄。
  Widget _buildField({
    required String label,
    required TextEditingController controller,
    required Key fieldKey,
    TextInputType? keyboardType,
    bool obscureText = false,
  }) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: zenFont(ZenFontWeight.medium, size: 12)),
        const SizedBox(height: 4),
        TextField(
          key: fieldKey,
          controller: controller,
          keyboardType: keyboardType,
          obscureText: obscureText,
          autocorrect: false,
          style: zenFont(ZenFontWeight.regular, size: 12),
          decoration: InputDecoration(
            isDense: true,
            filled: true,
            fillColor: Colors.white,
            contentPadding: const EdgeInsets.symmetric(
              horizontal: 10,
              vertical: 10,
            ),
            border: OutlineInputBorder(
              borderRadius: BorderRadius.circular(5),
              borderSide: const BorderSide(color: AppColors.formBorder),
            ),
            enabledBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(5),
              borderSide: const BorderSide(color: AppColors.formBorder),
            ),
            focusedBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(5),
              borderSide: const BorderSide(color: AppColors.main),
            ),
          ),
        ),
      ],
    );
  }
}
