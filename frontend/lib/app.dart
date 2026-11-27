import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import 'config/app_colors.dart';
import 'controller/session_controller.dart';
import 'views/custom_tab_view.dart';
import 'views/error_view.dart';
import 'views/loading_view.dart';
import 'views/login_view.dart';
import 'views/register_view.dart';

/// アプリ本体（MaterialApp）。
///
/// 各 controller や repository は、この上の Provider（main.dart）から渡される。
class MeechaApp extends StatelessWidget {
  const MeechaApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'meecha',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        fontFamily: 'ZenMaruGothic',
        scaffoldBackgroundColor: AppColors.bg,
        colorScheme: ColorScheme.fromSeed(
          seedColor: AppColors.main,
          surface: AppColors.bg,
        ),
      ),
      home: const AppRoot(),
    );
  }
}

/// ログイン状態に応じて、表示する画面を切り替える。
/// 旧アプリの MeechaApp の「読み込み中 / エラー / ログイン / メイン」の切り替えに相当する。
class AppRoot extends StatelessWidget {
  const AppRoot({super.key});

  @override
  Widget build(BuildContext context) {
    final session = context.watch<SessionController>();

    switch (session.status) {
      case SessionStatus.loading:
        return const LoadingView();
      case SessionStatus.error:
        return ErrorView(
          message: session.errorMessage,
          onRetry: session.initialize,
        );
      case SessionStatus.loggedOut:
        return const LoginView();
      case SessionStatus.needsProfile:
        return const RegisterView();
      case SessionStatus.loggedIn:
        return const CustomTabView();
    }
  }
}
