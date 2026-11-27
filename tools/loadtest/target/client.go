// Package target は、負荷をかける対象（backend の API）を呼び出す。
package target

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/meecha/loadtest/identity"
	"github.com/meecha/loadtest/metrics"
)

// Response は、リクエスト 1 回分の結果。
type Response struct {
	// Operation は、リクエストの種類（例: "POST /location/post"）。
	Operation string

	// Status は HTTP ステータスコード。レスポンスを受け取れなかったときは 0。
	Status int

	// ErrorKind は、レスポンスを受け取れなかった理由。受け取れたときは空。
	ErrorKind string

	Latency time.Duration
	At      time.Time

	// Body は、レスポンスの本文。
	Body []byte
}

// Metric は、集計用の結果に変換する。
func (response Response) Metric() metrics.Result {
	return metrics.Result{
		Operation: response.Operation,
		Status:    response.Status,
		ErrorKind: response.ErrorKind,
		Latency:   response.Latency,
		At:        response.At,
	}
}

// Client は、backend の API を、モックユーザーとして呼び出す。
type Client struct {
	baseURL    string
	httpClient *http.Client
	tokens     *identity.TokenSource
	timeout    time.Duration

	// clientIPHeader は、ユーザーごとの接続元 IP を名乗るヘッダーの名前。空なら付けない。
	clientIPHeader string
}

// NewClient は Client を作る。maxConnections は、同時につなぐ接続数の目安（ユーザー数など）。
// clientIPHeader を指定すると、ユーザーごとに別の接続元 IP を、そのヘッダーで名乗る。
func NewClient(baseURL string, tokens *identity.TokenSource, timeout time.Duration, maxConnections int, clientIPHeader string) *Client {
	transport := &http.Transport{
		// 接続を使い回して、毎回の接続の確立ではなく、API の処理の負荷を測る。
		MaxIdleConns:        maxConnections,
		MaxIdleConnsPerHost: maxConnections,
		IdleConnTimeout:     90 * time.Second,
		DialContext:         (&net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}).DialContext,
	}
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Transport: transport},
		tokens:     tokens,
		timeout:    timeout,

		clientIPHeader: clientIPHeader,
	}
}

// Close は、保持している接続を閉じる。
func (client *Client) Close() {
	client.httpClient.CloseIdleConnections()
}

// Do は、ユーザー userID として、リクエストを 1 回送る。
//
// 実行を中断（ctx のキャンセル）しても、送信済みのリクエストは、タイムアウトまで待って結果を記録する。
// 中断したことで、失敗として数えられてしまうのを避けるため。
func (client *Client) Do(ctx context.Context, userID string, method string, path string, query url.Values, body any) Response {
	response := Response{Operation: method + " " + path, At: time.Now()}

	tokenText, err := client.tokens.Token(userID)
	if err != nil {
		response.ErrorKind = "token"
		return response
	}

	requestURL := client.baseURL + path
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			response.ErrorKind = "other"
			return response
		}
		requestBody = bytes.NewReader(encoded)
	}

	requestCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), client.timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, method, requestURL, requestBody)
	if err != nil {
		response.ErrorKind = "other"
		return response
	}
	request.Header.Set("Authorization", "Bearer "+tokenText)
	if client.clientIPHeader != "" {
		request.Header.Set(client.clientIPHeader, clientIPOf(userID))
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	// 時間は、レスポンスの本文をすべて受け取るまでを測る。
	response.At = time.Now()
	httpResponse, err := client.httpClient.Do(request)
	if err != nil {
		response.Latency = time.Since(response.At)
		response.ErrorKind = classifyError(err)
		return response
	}
	defer httpResponse.Body.Close()

	response.Status = httpResponse.StatusCode
	response.Body, err = io.ReadAll(httpResponse.Body)
	response.Latency = time.Since(response.At)
	if err != nil {
		// 本文の途中で切れた。ステータスコードは受け取っているが、失敗として扱う。
		response.ErrorKind = classifyError(err)
	}
	return response
}

// clientIPOf は、ユーザー ID から、そのユーザーの接続元 IP（10.x.y.z の、プライベートアドレス）を決める。
// 同じユーザーは、いつも同じ IP になり、ユーザーが違えば、ほぼ必ず違う IP になる。
func clientIPOf(userID string) string {
	// UUID の先頭 6 桁（16 進数）を、3 バイトとして使う。
	digits := strings.ReplaceAll(userID, "-", "")
	if len(digits) < 6 {
		return "10.0.0.1"
	}
	first, _ := strconv.ParseUint(digits[0:2], 16, 8)
	second, _ := strconv.ParseUint(digits[2:4], 16, 8)
	third, _ := strconv.ParseUint(digits[4:6], 16, 8)
	return fmt.Sprintf("10.%d.%d.%d", first, second, third)
}

// Health は、対象が起動していて、疎通できるかを確認する（結果は集計しない）。
//
// リダイレクトは追わない。ポートを別のサービスが使っているときに、その転送先（https など）まで
// 追いかけて、分かりにくい証明書のエラーになるのを避けて、何が返ったかをそのまま伝える。
func (client *Client) Health(ctx context.Context) error {
	healthCtx, cancel := context.WithTimeout(ctx, client.timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(healthCtx, http.MethodGet, client.baseURL+"/health", nil)
	if err != nil {
		return err
	}
	healthClient := *client.httpClient
	healthClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	httpResponse, err := healthClient.Do(request)
	if err != nil {
		return err
	}
	defer httpResponse.Body.Close()
	_, _ = io.Copy(io.Discard, httpResponse.Body)

	switch {
	case httpResponse.StatusCode == http.StatusOK:
		return nil
	case httpResponse.StatusCode >= 300 && httpResponse.StatusCode < 400:
		return fmt.Errorf("GET /health が %s を返し、%s へ転送されました。"+
			"-target のポートを、別のサービスが使っている可能性があります（meecha の backend ではないかもしれません）",
			httpResponse.Status, httpResponse.Header.Get("Location"))
	default:
		return fmt.Errorf("GET /health が %s を返しました。meecha の backend の URL か確認してください", httpResponse.Status)
	}
}

// classifyError は、通信エラーを、レポートに出す理由の種類に分ける。
func classifyError(err error) string {
	var networkError net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.As(err, &networkError) && networkError.Timeout():
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	}

	var operationError *net.OpError
	if errors.As(err, &operationError) {
		return "connection"
	}
	return "other"
}
