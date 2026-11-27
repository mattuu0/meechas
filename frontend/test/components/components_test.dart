import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:meecha/components/app_buttons.dart';
import 'package:meecha/components/app_toggle.dart';
import 'package:meecha/components/friend_tab_frame.dart';
import 'package:meecha/components/user_avatar.dart';
import 'package:meecha/components/user_card.dart';
import 'package:meecha/components/user_location_marker.dart';
import 'package:meecha/components/wheel_dialog.dart';

import '../widget_helpers.dart';

void main() {
  group('UserLocationMarker', () {
    testWidgets('方角があるときは、向きを示す扇形を表示する', (tester) async {
      await pumpScreen(tester, const UserLocationMarker(heading: 90));

      expect(find.byKey(const Key('user_heading_cone')), findsOneWidget);
    });

    testWidgets('方角が分からないときは、扇形を出さず丸だけを表示する', (tester) async {
      await pumpScreen(tester, const UserLocationMarker());

      expect(find.byKey(const Key('user_heading_cone')), findsNothing);
    });
  });

  group('UserAvatar', () {
    testWidgets('名前の頭文字を大文字で表示する', (tester) async {
      await pumpScreen(tester, const UserAvatar(name: 'alice'));

      expect(find.text('A'), findsOneWidget);
    });

    testWidgets('絵文字のアイコンがあるときは、頭文字の代わりに表示する', (tester) async {
      await pumpScreen(tester, const UserAvatar(name: 'alice', icon: '🐱'));

      expect(find.text('🐱'), findsOneWidget);
      expect(find.text('A'), findsNothing);
    });

    testWidgets('日本語の名前は、最初の 1 文字を表示する', (tester) async {
      await pumpScreen(tester, const UserAvatar(name: 'かれんこん'));

      expect(find.text('か'), findsOneWidget);
    });

    testWidgets('絵文字で始まる名前でも、文字を壊さずに表示する', (tester) async {
      await pumpScreen(tester, const UserAvatar(name: '😀smile'));

      expect(find.text('😀'), findsOneWidget);
    });

    testWidgets('名前が空なら、? を表示する', (tester) async {
      await pumpScreen(tester, const UserAvatar(name: ''));

      expect(find.text('?'), findsOneWidget);
    });
  });

  group('UserCard', () {
    testWidgets('名前と、補助の文字、ボタンを表示する', (tester) async {
      var pressed = false;
      await pumpScreen(
        tester,
        UserCard(
          name: 'alice',
          subtitle: 'どこにいるかわからない',
          actions: [NoButton(onPressed: () => pressed = true)],
        ),
      );

      expect(find.text('alice'), findsOneWidget);
      expect(find.text('どこにいるかわからない'), findsOneWidget);

      await tester.tap(find.byType(NoButton));
      expect(pressed, isTrue);
    });
  });

  group('RequestButton', () {
    testWidgets('申請済みのときは、押しても反応しない', (tester) async {
      var pressCount = 0;
      await pumpScreen(
        tester,
        RequestButton(isRequested: true, onPressed: () => pressCount++),
      );

      await tester.tap(find.text('申請済み'));

      expect(pressCount, 0);
    });

    testWidgets('申請前は、押すと反応する', (tester) async {
      var pressCount = 0;
      await pumpScreen(tester, RequestButton(onPressed: () => pressCount++));

      await tester.tap(find.text('申請'));

      expect(pressCount, 1);
    });
  });

  group('FriendTabFrame', () {
    testWidgets('3 つのタブを表示し、タップした番号を通知する', (tester) async {
      final selected = <int>[];
      await pumpScreen(
        tester,
        FriendTabFrame(
          selectedIndex: 0,
          onSelected: selected.add,
          child: const Text('中身'),
        ),
      );

      for (final label in FriendTabFrame.tabLabels) {
        expect(find.text(label), findsOneWidget);
      }
      expect(find.text('中身'), findsOneWidget);

      await tester.tap(find.text('承認前'));
      await tester.tap(find.text('申請中'));

      expect(selected, [1, 2]);
    });
  });

  group('AppToggle', () {
    testWidgets('タップすると、反転した値を通知する', (tester) async {
      bool? changedTo;
      await pumpScreen(
        tester,
        AppToggle(
          label: '通知設定',
          value: true,
          onChanged: (value) => changedTo = value,
        ),
      );

      await tester.tap(find.text('通知設定'));

      expect(changedTo, isFalse);
    });
  });

  group('WheelDialog', () {
    Future<void> pumpDialog(
      WidgetTester tester, {
      required int initialValue,
      required VoidCallback onCancel,
      required ValueChanged<int> onConfirm,
    }) {
      return pumpScreen(
        tester,
        WheelDialog(
          title: '範囲(半径m)を設定',
          options: const [50, 200, 500, 1000],
          initialValue: initialValue,
          onCancel: onCancel,
          onConfirm: onConfirm,
        ),
      );
    }

    testWidgets('最初は、指定した値が選ばれていて、決定でその値を返す', (tester) async {
      int? confirmed;
      await pumpDialog(
        tester,
        initialValue: 200,
        onCancel: () {},
        onConfirm: (value) => confirmed = value,
      );

      await tester.tap(find.text('決定'));

      expect(confirmed, 200);
    });

    testWidgets('選択肢にない値を指定したら、先頭を選ぶ', (tester) async {
      int? confirmed;
      await pumpDialog(
        tester,
        initialValue: 999,
        onCancel: () {},
        onConfirm: (value) => confirmed = value,
      );

      await tester.tap(find.text('決定'));

      expect(confirmed, 50);
    });

    testWidgets('ホイールを動かすと、選んだ値を返す', (tester) async {
      int? confirmed;
      await pumpDialog(
        tester,
        initialValue: 50,
        onCancel: () {},
        onConfirm: (value) => confirmed = value,
      );

      await tester.drag(
        find.byType(ListWheelScrollView),
        const Offset(0, -72),
      ); // 2 つ進める
      await tester.pumpAndSettle();
      await tester.tap(find.text('決定'));

      expect(confirmed, 500);
    });

    testWidgets('戻るか、背景をタップすると、キャンセルになる', (tester) async {
      var cancelCount = 0;
      await pumpDialog(
        tester,
        initialValue: 50,
        onCancel: () => cancelCount++,
        onConfirm: (value) {},
      );

      await tester.tap(find.text('戻る'));
      await tester.tapAt(const Offset(10, 10)); // ダイアログの外側

      expect(cancelCount, 2);
    });
  });
}
