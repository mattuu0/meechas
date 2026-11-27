import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';
import 'package:provider/single_child_widget.dart';

/// テスト用の画面サイズを、スマートフォン相当（論理サイズ 390×844）にする。
/// 既定の画面（800×600）だと、縦長のレイアウトがあふれてしまうため。
void usePhoneScreen(WidgetTester tester) {
  tester.view.physicalSize = const Size(1170, 2532);
  tester.view.devicePixelRatio = 3.0;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
}

/// 画面を MaterialApp と Provider で包んで表示する。
Future<void> pumpScreen(
  WidgetTester tester,
  Widget screen, {
  List<SingleChildWidget> providers = const [],
}) async {
  usePhoneScreen(tester);

  final app = MaterialApp(home: Scaffold(body: screen));
  await tester.pumpWidget(
    providers.isEmpty ? app : MultiProvider(providers: providers, child: app),
  );
  // SVG などの非同期の読み込みを待つ。
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 50));
}

/// 画面内の文字を入力する。
Future<void> enterTextByKey(
  WidgetTester tester,
  String key,
  String text,
) async {
  await tester.enterText(find.byKey(Key(key)), text);
  await tester.pump();
}

/// キーで指定したウィジェットをタップして、画面が落ち着くまで待つ。
Future<void> tapByKey(WidgetTester tester, String key) async {
  await tester.tap(find.byKey(Key(key)));
  await tester.pumpAndSettle();
}
