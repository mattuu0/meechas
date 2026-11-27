import 'package:flutter_map/flutter_map.dart';
import 'package:latlong2/latlong.dart';
import 'package:material_ui/material_ui.dart';
import 'package:provider/provider.dart';

import '../components/app_buttons.dart';
import '../components/gradient_overlays.dart';
import '../components/map_tile_layer.dart';
import '../components/message_text.dart';
import '../components/svg_icon.dart';
import '../components/wheel_dialog.dart';
import '../config/app_colors.dart';
import '../config/app_text_styles.dart';
import '../controller/ignore_pin_controller.dart';
import '../controller/nearby_friend_controller.dart';
import '../controller/setting_controller.dart';
import '../model/ignore_pin.dart';
import '../repository/setting_repository.dart';
import '../service/location_provider.dart';

/// プライベート範囲（この範囲では位置を共有しない）を、地図にピンを置いて設定する画面。
/// 旧アプリの MapWrapperView に相当する。
class PrivateRangeView extends StatelessWidget {
  const PrivateRangeView({super.key, required this.onClose});

  /// 「戻る」で設定画面へ戻るときの処理。
  final VoidCallback onClose;

  @override
  Widget build(BuildContext context) {
    return ChangeNotifierProvider<IgnorePinController>(
      create: (context) =>
          IgnorePinController(context.read<SettingRepository>())..load(),
      child: _PrivateRangeBody(onClose: onClose),
    );
  }
}

class _PrivateRangeBody extends StatefulWidget {
  const _PrivateRangeBody({required this.onClose});

  final VoidCallback onClose;

  @override
  State<_PrivateRangeBody> createState() => _PrivateRangeBodyState();
}

class _PrivateRangeBodyState extends State<_PrivateRangeBody> {
  final MapController _mapController = MapController();

  /// ピンをドラッグしている最中か。この間は、地図自体が動かないようにする。
  bool _isDraggingPin = false;

  @override
  void dispose() {
    _mapController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final userLocation = context.read<NearbyFriendController>().userLocation;

    // 現在地を取得できるまでは、旧アプリと同じく読み込み中を表示する。
    return ValueListenableBuilder<GeoPoint?>(
      valueListenable: userLocation,
      builder: (context, location, child) {
        if (location == null) {
          return Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const CircularProgressIndicator(color: AppColors.main),
                const SizedBox(height: 16),
                Text(
                  '現在地を取得中…',
                  style: zenFont(ZenFontWeight.medium, size: 14),
                ),
              ],
            ),
          );
        }
        return _buildMap(
          context,
          LatLng(location.latitude, location.longitude),
        );
      },
    );
  }

  Widget _buildMap(BuildContext context, LatLng center) {
    final controller = context.watch<IgnorePinController>();

    return Stack(
      children: [
        FlutterMap(
          mapController: _mapController,
          options: MapOptions(
            initialCenter: center,
            initialZoom: 15,
            interactionOptions: InteractionOptions(
              flags: _isDraggingPin
                  ? InteractiveFlag.none
                  : InteractiveFlag.all,
            ),
            // ピンを置くモードならその場所に置く。移動中ならその場所へ移す。
            // それ以外では、選択を解除する。
            onTap: (tapPosition, point) => _onMapTap(controller, point),
          ),
          children: [
            const MapTileLayer(),
            // 範囲の円。半径をメートルで指定するので、拡大・縮小しても実際の範囲に合う。
            CircleLayer(
              circles: [
                for (final pin in controller.pins)
                  CircleMarker(
                    point: LatLng(pin.point.latitude, pin.point.longitude),
                    radius: pin.radiusMeters.toDouble(),
                    useRadiusInMeter: true,
                    // 選択中の範囲は、色を変えて目立たせる。
                    color: pin.id == controller.selectedPinId
                        ? AppColors.selected.withAlpha(0x59)
                        : const Color(0xBFFFFFFF),
                    borderColor: pin.id == controller.selectedPinId
                        ? AppColors.selected
                        : AppColors.main,
                    borderStrokeWidth: pin.id == controller.selectedPinId
                        ? 3
                        : 1,
                  ),
              ],
            ),
            MarkerLayer(
              markers: [
                for (final pin in controller.pins)
                  _buildPinMarker(context, controller, pin),
              ],
            ),
          ],
        ),
        const GradientOverlays(),
        if (controller.showPlusButton) _buildPlusButton(controller),
        _buildBottomButtons(context, controller),
        if (controller.isRadiusDialogOpen && controller.selectedPin != null)
          Positioned.fill(
            child: WheelDialog(
              title: '範囲(半径m)を変更',
              options: SettingController.radiusOptions,
              initialValue: controller.selectedPin!.radiusMeters,
              onCancel: controller.cancelRadiusDialog,
              onConfirm: (radius) => _updateRadius(context, controller, radius),
            ),
          ),
        if (controller.isDialogOpen)
          Positioned.fill(
            child: WheelDialog(
              title: '範囲(半径m)を選択してください',
              options: SettingController.radiusOptions,
              initialValue: controller.selectedRadius,
              onCancel: controller.cancelDialog,
              onConfirm: controller.confirmDialog,
            ),
          ),
      ],
    );
  }

  /// 範囲の中心に表示する、鍵のピン。タップで選択、（追加中・移動中は）ドラッグで移動できる。
  Marker _buildPinMarker(
    BuildContext context,
    IgnorePinController controller,
    IgnorePin pin,
  ) {
    final isSelected = pin.id == controller.selectedPinId;
    return Marker(
      point: LatLng(pin.point.latitude, pin.point.longitude),
      width: 56,
      height: 56,
      child: GestureDetector(
        key: Key('pin_${pin.id}'),
        behavior: HitTestBehavior.opaque,
        onTap: () => controller.selectPin(pin.id),
        onLongPress: () => _showPinMenu(context, controller, pin),
        onPanStart: (details) {
          if (controller.canDrag(pin.id)) {
            setState(() => _isDraggingPin = true);
          }
        },
        onPanUpdate: (details) {
          if (!controller.canDrag(pin.id)) {
            return;
          }
          // ピンの画面上の位置を、指の動いた分だけずらして、地図上の座標に戻す。
          final camera = _mapController.camera;
          final currentOffset = camera.latLngToScreenOffset(
            LatLng(pin.point.latitude, pin.point.longitude),
          );
          final movedPoint = camera.screenOffsetToLatLng(
            currentOffset + details.delta,
          );
          controller.movePin(
            pin.id,
            GeoPoint(movedPoint.latitude, movedPoint.longitude),
          );
        },
        onPanEnd: (details) => setState(() => _isDraggingPin = false),
        onPanCancel: () => setState(() => _isDraggingPin = false),
        child: Center(
          // 選択中のピンは、背景に色をつけて目立たせる。
          child: Container(
            width: isSelected ? 40 : 25,
            height: isSelected ? 40 : 25,
            alignment: Alignment.center,
            decoration: isSelected
                ? const BoxDecoration(
                    color: AppColors.selected,
                    shape: BoxShape.circle,
                  )
                : null,
            child: const SvgIcon('lock_key', width: 25, height: 25),
          ),
        ),
      ),
    );
  }

  /// 右下の「＋」ボタン。範囲を追加する。
  Widget _buildPlusButton(IgnorePinController controller) {
    return Positioned(
      right: 30,
      bottom: 120,
      child: GestureDetector(
        key: const Key('plus_button'),
        onTap: controller.openDialog,
        child: Container(
          width: 60,
          height: 60,
          decoration: BoxDecoration(
            color: Colors.white,
            shape: BoxShape.circle,
            border: Border.all(color: AppColors.main),
          ),
          child: const Icon(Icons.add, size: 28, color: AppColors.icon),
        ),
      ),
    );
  }

  /// 下の「戻る」「決定」ボタン。
  Widget _buildBottomButtons(
    BuildContext context,
    IgnorePinController controller,
  ) {
    if (controller.isMoving) {
      return _bottomRow([
        BackButtonLabel(onPressed: controller.cancelMove),
        NextButtonLabel(onPressed: () => _finishMove(context, controller)),
      ], hint: '地図をタップするか、ピンをドラッグして動かします');
    }
    if (controller.selectedPin != null && !controller.isRadiusDialogOpen) {
      final selected = controller.selectedPin!;
      return _bottomRow(
        [
          LabelButton(
            key: const Key('pin_move_button'),
            label: '移動',
            color: AppColors.main,
            width: 90,
            onPressed: controller.startMove,
          ),
          LabelButton(
            key: const Key('pin_radius_button'),
            label: '範囲',
            color: AppColors.main,
            width: 90,
            onPressed: controller.openRadiusDialog,
          ),
          LabelButton(
            key: const Key('pin_close_button'),
            label: '閉じる',
            color: AppColors.meechaGray,
            width: 90,
            onPressed: controller.clearSelection,
          ),
        ],
        hint: '選択中: 半径 ${selected.radiusMeters}m',
        below: LabelButton(
          key: const Key('pin_delete_button'),
          label: '削除',
          color: AppColors.meechaRed,
          width: 300,
          onPressed: () => _confirmDelete(context, controller, selected),
        ),
      );
    }
    if (controller.isEditing) {
      return Align(
        alignment: Alignment.bottomCenter,
        child: Padding(
          padding: const EdgeInsets.only(bottom: 130),
          child: SizedBox(
            width: 300,
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                BackButtonLabel(onPressed: controller.cancelEditing),
                NextButtonLabel(
                  onPressed: () => _finishEditing(context, controller),
                ),
              ],
            ),
          ),
        ),
      );
    }
    if (controller.showPlusButton) {
      return Align(
        alignment: Alignment.bottomCenter,
        child: Padding(
          padding: const EdgeInsets.only(bottom: 130),
          child: BackButtonLabel(
            onPressed: () => _saveAndClose(context, controller),
          ),
        ),
      );
    }
    return const SizedBox.shrink();
  }

  /// 下に並べるボタンの行。[hint] があれば、その上に説明を、[below] があれば、その下にボタンを出す。
  Widget _bottomRow(List<Widget> buttons, {String? hint, Widget? below}) {
    return Align(
      alignment: Alignment.bottomCenter,
      child: Padding(
        padding: const EdgeInsets.only(bottom: 130),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (hint != null) ...[
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 6,
                ),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(5),
                  border: Border.all(color: AppColors.selected),
                ),
                child: Text(
                  hint,
                  style: zenFont(ZenFontWeight.medium, size: 11),
                ),
              ),
              const SizedBox(height: 12),
            ],
            SizedBox(
              width: 300,
              child: Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: buttons,
              ),
            ),
            if (below != null) ...[const SizedBox(height: 12), below],
          ],
        ),
      ),
    );
  }

  /// ピンを長押ししたときのメニュー。ピンを選択したうえで、移動・範囲・削除を選べる。
  Future<void> _showPinMenu(
    BuildContext context,
    IgnorePinController controller,
    IgnorePin pin,
  ) async {
    // 追加の編集中・移動中は、メニューを出さない。
    if (controller.isEditing ||
        controller.isMoving ||
        controller.isRadiusDialogOpen) {
      return;
    }
    controller.selectPin(pin.id);
    if (controller.selectedPinId != pin.id) {
      controller.selectPin(pin.id); // すでに選択中だった場合は、解除されてしまうので選び直す。
    }

    final action = await showModalBottomSheet<String>(
      context: context,
      backgroundColor: AppColors.bg,
      builder: (sheetContext) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final item in const [
              ('move', '移動', AppColors.font),
              ('radius', '範囲（半径）を変更', AppColors.font),
              ('delete', '削除', AppColors.meechaRed),
            ])
              ListTile(
                key: Key('pin_menu_${item.$1}'),
                title: Text(
                  item.$2,
                  style: zenFont(
                    ZenFontWeight.medium,
                    size: 15,
                    color: item.$3,
                  ),
                ),
                onTap: () => Navigator.of(sheetContext).pop(item.$1),
              ),
          ],
        ),
      ),
    );

    if (!context.mounted) {
      return;
    }
    switch (action) {
      case 'move':
        controller.startMove();
      case 'radius':
        controller.openRadiusDialog();
      case 'delete':
        await _confirmDelete(context, controller, pin);
    }
  }

  /// 地図をタップしたときの処理。
  void _onMapTap(IgnorePinController controller, LatLng point) {
    if (controller.isMoving) {
      controller.moveSelectedTo(GeoPoint(point.latitude, point.longitude));
    } else if (controller.isPinModeEnabled) {
      _placePin(controller, point);
    } else {
      controller.clearSelection();
    }
  }

  /// 移動の「決定」。保存して、移動を終える。
  Future<void> _finishMove(
    BuildContext context,
    IgnorePinController controller,
  ) async {
    final error = await controller.finishMove();
    if (error != null && context.mounted) {
      showMessage(context, error);
    }
  }

  /// 半径を変更する。
  Future<void> _updateRadius(
    BuildContext context,
    IgnorePinController controller,
    int radiusMeters,
  ) async {
    final error = await controller.updateSelectedRadius(radiusMeters);
    if (error != null && context.mounted) {
      showMessage(context, error);
    }
  }

  void _placePin(IgnorePinController controller, LatLng point) {
    final placed = controller.placePin(
      GeoPoint(point.latitude, point.longitude),
    );
    if (!placed) {
      showMessage(context, 'プライベート範囲は最大 ${IgnorePinController.maxPins} 件までです');
    }
  }

  /// 編集モードの「決定」。保存して、通常の表示に戻る。
  Future<void> _finishEditing(
    BuildContext context,
    IgnorePinController controller,
  ) async {
    final error = await controller.finishEditing();
    if (error != null && context.mounted) {
      showMessage(context, error);
    }
  }

  /// 通常の表示の「戻る」。保存して、設定画面へ戻る。
  Future<void> _saveAndClose(
    BuildContext context,
    IgnorePinController controller,
  ) async {
    final error = await controller.save();
    if (error != null && context.mounted) {
      showMessage(context, error);
      return;
    }
    widget.onClose();
  }

  /// ピンを削除してよいか確認する。
  Future<void> _confirmDelete(
    BuildContext context,
    IgnorePinController controller,
    IgnorePin pin,
  ) async {
    controller.requestDelete(pin.id);
    if (controller.pinToDelete == null) {
      return; // 編集中なので、削除の確認は出さない。
    }

    final shouldDelete = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('ピンを削除しますか？', style: zenFont(ZenFontWeight.bold, size: 16)),
        content: Text(
          'このピンを削除してもよろしいですか？',
          style: zenFont(ZenFontWeight.regular, size: 13),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(
              'キャンセル',
              style: zenFont(
                ZenFontWeight.medium,
                size: 14,
                color: AppColors.font,
              ),
            ),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(
              '削除',
              style: zenFont(
                ZenFontWeight.medium,
                size: 14,
                color: AppColors.meechaRed,
              ),
            ),
          ),
        ],
      ),
    );

    if (shouldDelete != true) {
      controller.cancelDelete();
      return;
    }
    final error = await controller.confirmDelete();
    if (error != null && context.mounted) {
      showMessage(context, error);
    }
  }
}
