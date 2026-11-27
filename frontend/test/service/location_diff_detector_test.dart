import 'package:flutter_test/flutter_test.dart';
import 'package:meecha/model/nearby_friend.dart';
import 'package:meecha/service/location_diff_detector.dart';

import '../fakes.dart';

LocationResult resultOf(List<String> userIds) {
  return LocationResult(
    shared: true,
    friends: [for (final userId in userIds) nearbyFriend(userId)],
  );
}

List<String> addedIds(LocationDiffDetector detector, LocationResult? result) {
  return detector.detectAdded(result).map((friend) => friend.userId).toList();
}

void main() {
  test('初回は、近くにいる全員を新しく来たものとして返す', () {
    final detector = LocationDiffDetector();

    expect(addedIds(detector, resultOf(['a', 'b'])), ['a', 'b']);
  });

  test('2 回目以降は、前回いなかったフレンドだけを返す', () {
    final detector = LocationDiffDetector();
    addedIds(detector, resultOf(['a']));

    expect(addedIds(detector, resultOf(['a', 'b'])), ['b']);
  });

  test('前回と同じなら、何も返さない', () {
    final detector = LocationDiffDetector();
    addedIds(detector, resultOf(['a', 'b']));

    expect(addedIds(detector, resultOf(['a', 'b'])), isEmpty);
  });

  test('いったん離れて戻ってきたフレンドは、また新しく来たものとして返す', () {
    final detector = LocationDiffDetector();
    addedIds(detector, resultOf(['a']));
    addedIds(detector, resultOf([]));

    expect(addedIds(detector, resultOf(['a'])), ['a']);
  });

  test('結果が null のときは何も返さず、前回の記録も変えない', () {
    final detector = LocationDiffDetector();
    addedIds(detector, resultOf(['a']));

    expect(addedIds(detector, null), isEmpty);
    expect(addedIds(detector, resultOf(['a'])), isEmpty);
  });

  test('reset すると、次は初回として扱う', () {
    final detector = LocationDiffDetector();
    addedIds(detector, resultOf(['a']));

    detector.reset();

    expect(addedIds(detector, resultOf(['a'])), ['a']);
  });
}
