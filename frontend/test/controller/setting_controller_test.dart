import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/controller/setting_controller.dart';
import 'package:meecha/model/api_exception.dart';

import '../fakes.dart';

void main() {
  late FakeSettingRepository repository;
  late FakePreferenceStore preferences;

  SettingController createController() {
    return SettingController(repository: repository, preferences: preferences);
  }

  setUp(() {
    repository = FakeSettingRepository();
    preferences = FakePreferenceStore();
  });

  test('通知距離の選択肢は、旧アプリと同じ 6 つ', () {
    expect(SettingController.radiusOptions, [50, 200, 500, 1000, 3000, 5000]);
  });

  test('load で backend の通知距離を取得する', () async {
    repository.radius = 3000;
    final controller = createController();

    await controller.load();

    expect(controller.radiusMeters, 3000);
  });

  test('load に失敗しても、直前の値を保つ', () async {
    final controller = createController();
    repository.errorToThrow = const ApiException('接続できません');

    await controller.load();

    expect(controller.radiusMeters, 1000);
  });

  test('updateRadius が成功したら、backend と画面の値を更新する', () async {
    final controller = createController();

    final error = await controller.updateRadius(200);

    expect(error, isNull);
    expect(repository.radius, 200);
    expect(controller.radiusMeters, 200);
  });

  test('updateRadius が失敗したら、エラーメッセージを返し、値は変えない', () async {
    final controller = createController();
    repository.errorToThrow = const ApiException(
      'radius_meters は 50〜10000 の範囲で指定してください',
      statusCode: 400,
    );

    final error = await controller.updateRadius(200);

    expect(error, contains('50〜10000'));
    expect(controller.radiusMeters, 1000);
  });

  test('通知設定は、最初はオン', () {
    expect(createController().notificationsEnabled, isTrue);
  });

  test('通知設定は、端末に保存した値を引き継ぐ', () {
    preferences.values[SettingController.notificationsEnabledKey] = false;

    expect(createController().notificationsEnabled, isFalse);
  });

  test('通知設定を切り替えると、端末に保存する', () async {
    final controller = createController();

    await controller.setNotificationsEnabled(false);

    expect(controller.notificationsEnabled, isFalse);
    expect(
      preferences.values[SettingController.notificationsEnabledKey],
      isFalse,
    );
  });
}
