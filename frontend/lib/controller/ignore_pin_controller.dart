import 'package:flutter/foundation.dart';

import '../model/api_exception.dart';
import '../model/ignore_pin.dart';
import '../repository/setting_repository.dart';
import '../service/location_provider.dart';

/// プライベート範囲（除外範囲）の編集画面の状態を管理する。
/// 旧アプリの MapWrapperView の @State と、PrivatePinModel に相当する。
///
/// 画面の流れ:
/// 1. 通常の表示（＋ボタンと「戻る」ボタン）。ピンをタップすると削除の確認が出る
/// 2. ＋ボタン → 半径を選ぶダイアログ
/// 3. 「決定」→ 編集モード。地図をタップしてピンを置き、ドラッグで位置を調整する
/// 4. 「決定」で保存、「戻る」で編集前の状態に戻す
class IgnorePinController extends ChangeNotifier {
  IgnorePinController(this._repository);

  /// backend に登録できる除外範囲の最大数。
  static const int maxPins = 20;

  final SettingRepository _repository;

  List<IgnorePin> _pins = const [];

  /// 編集を始める前のピン。「戻る」で元に戻すために覚えておく。
  List<IgnorePin> _pinsBeforeEditing = const [];

  int _nextPinNumber = 0;

  bool _showPlusButton = true;
  bool _isEditing = false;
  bool _isPinModeEnabled = false;
  bool _isDragging = false;
  bool _isDialogOpen = false;
  int _selectedRadius = 50;
  IgnorePin? _pinToDelete;

  List<IgnorePin> get pins => _pins;

  /// ＋ボタンを表示するか。
  bool get showPlusButton => _showPlusButton;

  /// 編集モード（「戻る」「決定」ボタンを表示する）か。
  bool get isEditing => _isEditing;

  /// 次に地図をタップしたとき、ピンを置くか。
  bool get isPinModeEnabled => _isPinModeEnabled;

  /// ピンをドラッグで動かせるか。
  bool get isDragging => _isDragging;

  /// 半径を選ぶダイアログを表示するか。
  bool get isDialogOpen => _isDialogOpen;

  /// ダイアログで選んだ半径（メートル）。新しく置くピンに使う。
  int get selectedRadius => _selectedRadius;

  /// 削除の確認を表示しているピン。なければ null。
  IgnorePin? get pinToDelete => _pinToDelete;

  /// backend から登録済みの除外範囲を読み込む。
  Future<void> load() async {
    try {
      final areas = await _repository.getIgnoreAreas();
      _pins = [
        for (final area in areas)
          IgnorePin(
            id: _newPinId(),
            point: GeoPoint(area.latitude, area.longitude),
            radiusMeters: area.radiusMeters,
            name: area.name,
          ),
      ];
      notifyListeners();
    } on ApiException catch (error) {
      debugPrint('プライベート範囲の取得に失敗しました: ${error.message}');
    }
  }

  /// ＋ボタンを押した。半径を選ぶダイアログを開く。
  void openDialog() {
    _isDialogOpen = true;
    _showPlusButton = false;
    notifyListeners();
  }

  /// ダイアログで「戻る」を押した（または背景をタップした）。
  void cancelDialog() {
    _isDialogOpen = false;
    _showPlusButton = true;
    _isEditing = false;
    _isPinModeEnabled = false;
    _isDragging = false;
    notifyListeners();
  }

  /// ダイアログで半径を決定した。編集モードに入る。
  void confirmDialog(int radiusMeters) {
    _selectedRadius = radiusMeters;
    _pinsBeforeEditing = _pins;
    _isDialogOpen = false;
    _isEditing = true;
    _isPinModeEnabled = true;
    _isDragging = true;
    notifyListeners();
  }

  /// 地図をタップしたときの処理。ピンを置けたら true、上限に達していて置けなければ false。
  bool placePin(GeoPoint point) {
    if (!_isPinModeEnabled) {
      return true;
    }
    if (_pins.length >= maxPins) {
      return false;
    }

    _pins = [
      ..._pins,
      IgnorePin(id: _newPinId(), point: point, radiusMeters: _selectedRadius),
    ];
    // 1 回置いたら、次のタップでは置かない（旧アプリと同じ）。ドラッグでの調整は続けられる。
    _isPinModeEnabled = false;
    notifyListeners();
    return true;
  }

  /// ピンをドラッグして動かした。
  void movePin(String pinId, GeoPoint point) {
    _pins = [
      for (final pin in _pins) pin.id == pinId ? pin.copyWith(point: point) : pin,
    ];
    notifyListeners();
  }

  /// ピンをタップした。編集中でなければ、削除の確認を出す。
  void requestDelete(String pinId) {
    if (_isPinModeEnabled || _isDragging) {
      return;
    }
    for (final pin in _pins) {
      if (pin.id == pinId) {
        _pinToDelete = pin;
        notifyListeners();
        return;
      }
    }
  }

  /// 削除の確認で「削除」を押した。ピンを消し、すぐに backend へ保存する。
  Future<String?> confirmDelete() async {
    final target = _pinToDelete;
    _pinToDelete = null;
    if (target != null) {
      _pins = _pins.where((pin) => pin.id != target.id).toList();
    }
    notifyListeners();
    return save();
  }

  /// 削除の確認で「キャンセル」を押した。
  void cancelDelete() {
    _pinToDelete = null;
    notifyListeners();
  }

  /// 編集モードの「決定」。保存して通常の表示に戻る。失敗したらエラーメッセージを返す。
  Future<String?> finishEditing() async {
    final error = await save();
    if (error == null) {
      _resetMode();
      notifyListeners();
    }
    return error;
  }

  /// 編集モードの「戻る」。編集前の状態に戻し、通常の表示に戻る。
  void cancelEditing() {
    _pins = _pinsBeforeEditing;
    _resetMode();
    notifyListeners();
  }

  /// いまのピンを、除外範囲として backend にすべて保存する。失敗したらエラーメッセージを返す。
  Future<String?> save() async {
    try {
      await _repository.replaceIgnoreAreas(_pins.map((pin) => pin.toArea()).toList());
      return null;
    } on ApiException catch (error) {
      return error.message;
    }
  }

  void _resetMode() {
    _isEditing = false;
    _isPinModeEnabled = false;
    _isDragging = false;
    _showPlusButton = true;
  }

  String _newPinId() => 'pin-${_nextPinNumber++}';
}
