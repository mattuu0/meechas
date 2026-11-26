import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/ignore_pin_controller.dart';
import 'package:meecha/model/api_exception.dart';
import 'package:meecha/model/ignore_area.dart';
import 'package:meecha/service/location_provider.dart';

import '../fakes.dart';

const GeoPoint tokyo = GeoPoint(35.68, 139.76);

void main() {
  late FakeSettingRepository repository;
  late IgnorePinController controller;

  setUp(() {
    repository = FakeSettingRepository();
    controller = IgnorePinController(repository);
  });

  /// ダイアログで半径を決定して、編集モードに入った状態にする。
  void startEditing({int radius = 200}) {
    controller
      ..openDialog()
      ..confirmDialog(radius);
  }

  group('読み込み', () {
    test('backend の除外範囲をピンとして読み込む', () async {
      repository.ignoreAreas = const [
        IgnoreArea(name: '自宅', latitude: 35.1, longitude: 139.2, radiusMeters: 500),
      ];

      await controller.load();

      expect(controller.pins, hasLength(1));
      expect(controller.pins.single.name, '自宅');
      expect(controller.pins.single.radiusMeters, 500);
      expect(controller.pins.single.point, const GeoPoint(35.1, 139.2));
    });

    test('読み込みに失敗しても、ピンは空のまま', () async {
      repository.errorToThrow = const ApiException('接続できません');

      await controller.load();

      expect(controller.pins, isEmpty);
    });
  });

  group('画面の流れ', () {
    test('最初は＋ボタンだけが表示されている', () {
      expect(controller.showPlusButton, isTrue);
      expect(controller.isEditing, isFalse);
      expect(controller.isDialogOpen, isFalse);
    });

    test('＋ボタンを押すと、ダイアログが開き、＋ボタンが消える', () {
      controller.openDialog();

      expect(controller.isDialogOpen, isTrue);
      expect(controller.showPlusButton, isFalse);
    });

    test('ダイアログで戻ると、最初の状態に戻る', () {
      controller
        ..openDialog()
        ..cancelDialog();

      expect(controller.isDialogOpen, isFalse);
      expect(controller.showPlusButton, isTrue);
      expect(controller.isEditing, isFalse);
    });

    test('ダイアログで決定すると、選んだ半径で編集モードに入る', () {
      startEditing(radius: 1000);

      expect(controller.isDialogOpen, isFalse);
      expect(controller.isEditing, isTrue);
      expect(controller.isPinModeEnabled, isTrue);
      expect(controller.isDragging, isTrue);
      expect(controller.selectedRadius, 1000);
    });
  });

  group('ピンの操作', () {
    test('ピンを置くモードで地図をタップすると、選んだ半径のピンが置かれる', () {
      startEditing(radius: 500);

      final placed = controller.placePin(tokyo);

      expect(placed, isTrue);
      expect(controller.pins.single.point, tokyo);
      expect(controller.pins.single.radiusMeters, 500);
    });

    test('1 つ置いたら、次のタップではピンを置かない', () {
      startEditing();
      controller.placePin(tokyo);

      controller.placePin(const GeoPoint(35.0, 139.0));

      expect(controller.pins, hasLength(1));
      expect(controller.isPinModeEnabled, isFalse);
    });

    test('ピンを置くモードでなければ、タップしても置かれない', () {
      controller.placePin(tokyo);

      expect(controller.pins, isEmpty);
    });

    test('上限（20 件）に達していたら、置けずに false を返す', () async {
      repository.ignoreAreas = [
        for (var index = 0; index < IgnorePinController.maxPins; index++)
          IgnoreArea(name: 'p$index', latitude: 35, longitude: 139, radiusMeters: 50),
      ];
      await controller.load();
      startEditing();

      final placed = controller.placePin(tokyo);

      expect(placed, isFalse);
      expect(controller.pins, hasLength(IgnorePinController.maxPins));
    });

    test('ピンをドラッグすると、位置が変わる（半径は変わらない）', () {
      startEditing(radius: 200);
      controller.placePin(tokyo);
      final pinId = controller.pins.single.id;

      controller.movePin(pinId, const GeoPoint(35.7, 139.8));

      expect(controller.pins.single.point, const GeoPoint(35.7, 139.8));
      expect(controller.pins.single.radiusMeters, 200);
    });
  });

  group('削除', () {
    Future<String> loadOnePin() async {
      repository.ignoreAreas = const [
        IgnoreArea(name: '自宅', latitude: 35.1, longitude: 139.2, radiusMeters: 500),
      ];
      await controller.load();
      return controller.pins.single.id;
    }

    test('通常の表示でピンをタップすると、削除の確認が出る', () async {
      final pinId = await loadOnePin();

      controller.requestDelete(pinId);

      expect(controller.pinToDelete?.id, pinId);
    });

    test('編集中は、ピンをタップしても削除の確認は出ない', () async {
      final pinId = await loadOnePin();
      startEditing();

      controller.requestDelete(pinId);

      expect(controller.pinToDelete, isNull);
    });

    test('削除を確定すると、ピンを消して、すぐ backend に保存する', () async {
      final pinId = await loadOnePin();
      controller.requestDelete(pinId);

      final error = await controller.confirmDelete();

      expect(error, isNull);
      expect(controller.pins, isEmpty);
      expect(controller.pinToDelete, isNull);
      expect(repository.savedIgnoreAreas.single, isEmpty);
    });

    test('削除をキャンセルすると、ピンは残る', () async {
      final pinId = await loadOnePin();
      controller.requestDelete(pinId);

      controller.cancelDelete();

      expect(controller.pins, hasLength(1));
      expect(controller.pinToDelete, isNull);
    });
  });

  group('保存', () {
    test('決定すると、ピンを除外範囲として backend に保存し、通常の表示に戻る', () async {
      startEditing(radius: 200);
      controller.placePin(tokyo);

      final error = await controller.finishEditing();

      expect(error, isNull);
      final saved = repository.savedIgnoreAreas.single.single;
      expect(saved.latitude, tokyo.latitude);
      expect(saved.longitude, tokyo.longitude);
      expect(saved.radiusMeters, 200);
      expect(saved.name, 'プライベート範囲');
      expect(controller.isEditing, isFalse);
      expect(controller.isDragging, isFalse);
      expect(controller.showPlusButton, isTrue);
    });

    test('保存に失敗したら、エラーメッセージを返し、編集モードのまま（やり直せる）', () async {
      startEditing();
      controller.placePin(tokyo);
      repository.errorToThrow = const ApiException('除外範囲は最大 20 件までです', statusCode: 400);

      final error = await controller.finishEditing();

      expect(error, contains('20'));
      expect(controller.isEditing, isTrue);
      expect(controller.pins, hasLength(1));
    });

    test('戻ると、編集前のピンに戻し、保存はしない', () async {
      repository.ignoreAreas = const [
        IgnoreArea(name: '自宅', latitude: 35.1, longitude: 139.2, radiusMeters: 500),
      ];
      await controller.load();
      startEditing();
      controller.placePin(tokyo);
      expect(controller.pins, hasLength(2));

      controller.cancelEditing();

      expect(controller.pins, hasLength(1));
      expect(controller.pins.single.name, '自宅');
      expect(controller.isEditing, isFalse);
      expect(repository.savedIgnoreAreas, isEmpty);
    });
  });
}
