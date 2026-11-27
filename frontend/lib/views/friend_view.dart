import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/app_buttons.dart';
import '../components/friend_tab_frame.dart';
import '../components/message_text.dart';
import '../components/user_card.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/friend_controller.dart';
import '../controller/nearby_friend_controller.dart';
import 'friend_search_sheet.dart';

/// フレンド画面。「フレンド」「承認前」「申請中」の 3 つのタブと、ユーザー検索ボタンがある。
class FriendView extends StatefulWidget {
  const FriendView({super.key});

  @override
  State<FriendView> createState() => _FriendViewState();
}

class _FriendViewState extends State<FriendView> {
  int _selectedIndex = 0;

  @override
  void initState() {
    super.initState();
    // 画面を開いたときに、最新の一覧を読み込む。
    WidgetsBinding.instance.addPostFrameCallback((_) => _reload());
  }

  /// 表示中のタブに合わせて一覧を読み込み直す。
  Future<void> _reload() {
    final controller = context.read<FriendController>();
    return _selectedIndex == 0
        ? controller.loadFriends()
        : controller.loadRequests();
  }

  void _selectTab(int index) {
    setState(() => _selectedIndex = index);
    _reload();
  }

  @override
  Widget build(BuildContext context) {
    final topPadding = MediaQuery.paddingOf(context).top;
    final bottomPadding = MediaQuery.paddingOf(context).bottom;

    return Padding(
      padding: EdgeInsets.fromLTRB(
        24,
        topPadding + 12,
        24,
        bottomPadding + 100,
      ),
      child: Column(
        children: [
          // ロゴ（Header）の下の、ユーザー検索ボタン。
          const SizedBox(height: 28),
          Align(
            alignment: Alignment.centerRight,
            child: GestureDetector(
              key: const Key('friend_search_button'),
              onTap: () => showFriendSearchSheet(context),
              child: const Padding(
                padding: EdgeInsets.all(6),
                child: Icon(
                  Icons.person_add_alt_1_outlined,
                  size: 32,
                  color: AppColors.icon,
                ),
              ),
            ),
          ),
          Expanded(
            child: FriendTabFrame(
              selectedIndex: _selectedIndex,
              onSelected: _selectTab,
              child: _buildList(),
            ),
          ),
        ],
      ),
    );
  }

  /// 選択中のタブの一覧。
  Widget _buildList() {
    final controller = context.watch<FriendController>();
    // 近くにいるフレンド（通知距離の範囲内）だけが、位置を受け取れている。
    final nearby = {
      for (final friend in context.watch<NearbyFriendController>().friends)
        friend.userId: friend,
    };

    final List<Widget> cards;
    final String emptyText;
    switch (_selectedIndex) {
      case 0:
        emptyText = 'フレンドはまだいません';
        cards = [
          for (final friend in controller.friends)
            UserCard(
              name: friend.username,
              icon: friend.icon,
              borderColor: AppColors.formBorder,
              subtitle: nearby[friend.userId] == null
                  ? '近くにいません'
                  : '約${nearby[friend.userId]!.distanceMeters}m 先にいます',
              actions: [
                NoButton(
                  onPressed: () => _run(controller.deleteFriend(friend.userId)),
                ),
              ],
            ),
        ];
      case 1:
        emptyText = '承認待ちの申請はありません';
        cards = [
          for (final request in controller.received)
            UserCard(
              name: request.username,
              icon: request.icon,
              actions: [
                YesButton(
                  onPressed: () => _run(controller.accept(request.userId)),
                ),
                NoButton(
                  tooltip: '拒否',
                  onPressed: () => _run(controller.reject(request.userId)),
                ),
              ],
            ),
        ];
      default:
        emptyText = '申請中のユーザーはいません';
        cards = [
          for (final request in controller.sent)
            UserCard(
              name: request.username,
              icon: request.icon,
              actions: [
                NoButton(
                  tooltip: '申請を取り消す',
                  onPressed: () => _run(controller.cancel(request.userId)),
                ),
              ],
            ),
        ];
    }

    final loadError = controller.loadError;
    return RefreshIndicator(
      color: AppColors.main,
      onRefresh: _reload,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(20, 10, 20, 10),
        children: [
          if (loadError != null) ...[
            MessageText(loadError),
            const SizedBox(height: 12),
          ],
          if (cards.isEmpty && !controller.isLoading && loadError == null)
            Padding(
              padding: const EdgeInsets.only(top: 40),
              child: Center(
                child: Text(
                  emptyText,
                  style: zenFont(
                    ZenFontWeight.medium,
                    size: 12,
                    color: AppColors.formIcon,
                  ),
                ),
              ),
            ),
          if (cards.isEmpty && controller.isLoading)
            const Padding(
              padding: EdgeInsets.only(top: 40),
              child: Center(
                child: CircularProgressIndicator(color: AppColors.main),
              ),
            ),
          ...cards,
        ],
      ),
    );
  }

  /// ボタン操作の結果を待ち、失敗したらエラーメッセージを表示する。
  Future<void> _run(Future<String?> operation) async {
    final error = await operation;
    if (error != null && mounted) {
      showMessage(context, error);
    }
  }
}
