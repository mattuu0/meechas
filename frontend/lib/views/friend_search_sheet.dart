import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/app_buttons.dart';
import '../components/message_text.dart';
import '../components/user_card.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/friend_controller.dart';

/// ユーザー検索のシートを、画面の下から表示する。閉じたら検索結果を消す。
Future<void> showFriendSearchSheet(BuildContext context) async {
  final controller = context.read<FriendController>();
  await showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    backgroundColor: AppColors.bg,
    builder: (sheetContext) {
      // シートは別のルート（Navigator の上）に表示されるので、controller を渡し直す。
      return ChangeNotifierProvider<FriendController>.value(
        value: controller,
        child: const FriendSearchSheet(),
      );
    },
  );
  controller.clearSearch();
}

/// ユーザー検索シートの中身。旧アプリの FriendSearchSheet / SearchComp に相当する。
class FriendSearchSheet extends StatefulWidget {
  const FriendSearchSheet({super.key});

  @override
  State<FriendSearchSheet> createState() => _FriendSearchSheetState();
}

class _FriendSearchSheetState extends State<FriendSearchSheet> {
  final TextEditingController _textController = TextEditingController();

  /// 検索ボタンを一度でも押したか。押すまでは結果の欄を空にしておく。
  bool _hasSearched = false;

  @override
  void dispose() {
    _textController.dispose();
    super.dispose();
  }

  Future<void> _search() async {
    final keyword = _textController.text.trim();
    if (keyword.isEmpty) {
      return;
    }
    setState(() => _hasSearched = true);
    final error = await context.read<FriendController>().search(keyword);
    if (error != null && mounted) {
      showMessage(context, error);
    }
  }

  Future<void> _sendRequest(String userId) async {
    final error = await context.read<FriendController>().sendRequest(userId);
    if (!mounted) {
      return;
    }
    showMessage(context, error ?? 'フレンド申請を送りました');
  }

  @override
  Widget build(BuildContext context) {
    final controller = context.watch<FriendController>();
    final keyboardHeight = MediaQuery.viewInsetsOf(context).bottom;

    return Padding(
      padding: EdgeInsets.only(bottom: keyboardHeight),
      child: SizedBox(
        height: 500,
        child: Column(
          children: [
            const SizedBox(height: 24),
            Text('ユーザー検索', style: zenFont(ZenFontWeight.medium, size: 14)),
            const SizedBox(height: 24),
            _buildSearchField(),
            const SizedBox(height: 24),
            Expanded(
              child: Container(
                width: 330,
                margin: const EdgeInsets.only(bottom: 24),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: AppColors.main),
                ),
                child: _buildResults(controller),
              ),
            ),
          ],
        ),
      ),
    );
  }

  /// 検索の入力欄と、検索ボタン。
  Widget _buildSearchField() {
    final isEmpty = _textController.text.trim().isEmpty;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        SizedBox(
          width: 220,
          child: TextField(
            key: const Key('search_field'),
            controller: _textController,
            autocorrect: false,
            style: zenFont(ZenFontWeight.regular, size: 12),
            onChanged: (_) => setState(() {}),
            onSubmitted: (_) => _search(),
            decoration: InputDecoration(
              hintText: 'ユーザーネーム',
              hintStyle: zenFont(
                ZenFontWeight.regular,
                size: 12,
                color: AppColors.formFont,
              ),
              isDense: true,
              filled: true,
              fillColor: Colors.white,
              suffixIcon: const Icon(
                Icons.search,
                size: 18,
                color: AppColors.icon,
              ),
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
        ),
        const SizedBox(width: 4),
        // 入力が空のときは、灰色で押せない。
        LabelButton(
          key: const Key('search_button'),
          label: '検索',
          color: isEmpty ? AppColors.formFont : AppColors.main,
          width: 40,
          height: 35,
          fontSize: 10,
          onPressed: isEmpty ? null : _search,
        ),
      ],
    );
  }

  /// 検索結果の一覧。
  Widget _buildResults(FriendController controller) {
    if (!_hasSearched) {
      return const SizedBox.shrink();
    }
    if (controller.isSearching) {
      return const Center(
        child: CircularProgressIndicator(color: AppColors.main),
      );
    }
    if (controller.searchResults.isEmpty) {
      return Center(
        child: Text(
          '該当するユーザーが見つかりません',
          style: zenFont(
            ZenFontWeight.medium,
            size: 12,
            color: AppColors.formIcon,
          ),
        ),
      );
    }

    return ListView(
      padding: const EdgeInsets.all(20),
      children: [
        for (final user in controller.searchResults)
          UserCard(
            name: user.username,
            icon: user.icon,
            actions: [
              RequestButton(
                isRequested: controller.requestedUserIds.contains(user.userId),
                onPressed: () => _sendRequest(user.userId),
              ),
            ],
          ),
      ],
    );
  }
}
