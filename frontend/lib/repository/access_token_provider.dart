/// API 呼び出しに付けるアクセストークンを提供する。
///
/// ApiClient がトークンの取得方法（Firebase、キャッシュなど）を知らなくて済むように、
/// インターフェースにしている。テストでは偽物に差し替える。
abstract class AccessTokenProvider {
  /// アクセストークンを返す。ログインしていないなど、取得できないときは null。
  Future<String?> getAccessToken();

  /// 保持しているアクセストークンを捨てる（401 を受け取ったときなどに、取り直すため）。
  void clear();
}
