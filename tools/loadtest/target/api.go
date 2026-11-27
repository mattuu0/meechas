package target

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/meecha/loadtest/identity"
	"github.com/meecha/loadtest/metrics"
)

// IgnoreArea は、プライベート範囲（除外範囲）。
type IgnoreArea struct {
	Name         string  `json:"name"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	RadiusMeters int     `json:"radius_meters"`
}

// ReadOperation は、位置情報の更新のほかに、ときどき行う、読み取りの操作の種類。
type ReadOperation int

const (
	ReadFriendList ReadOperation = iota
	ReadFriendRequests
	ReadRadius
	ReadMe
	readOperationCount
)

// ReadOperationCount は、読み取りの操作の種類の数。ランダムに選ぶときに使う。
const ReadOperationCount = int(readOperationCount)

// RegisterUser は、ユーザーのプロフィール（ユーザー名）を登録する。
func (client *Client) RegisterUser(ctx context.Context, user identity.User) Response {
	return client.Do(ctx, user.ID, http.MethodPost, "/user/me", nil, map[string]string{"username": user.Username})
}

// SendFriendRequest は、fromUserID から toUserID へ、フレンド申請を送る。
func (client *Client) SendFriendRequest(ctx context.Context, fromUserID string, toUserID string) Response {
	return client.Do(ctx, fromUserID, http.MethodPost, "/friend/send", nil, map[string]string{"user_id": toUserID})
}

// AcceptFriendRequest は、userID が、requesterID から届いた申請を承認する。
func (client *Client) AcceptFriendRequest(ctx context.Context, userID string, requesterID string) Response {
	return client.Do(ctx, userID, http.MethodPost, "/friend/accept", nil, map[string]string{"user_id": requesterID})
}

// UpdateRadius は、通知距離（メートル）を設定する。
func (client *Client) UpdateRadius(ctx context.Context, userID string, radiusMeters int) Response {
	return client.Do(ctx, userID, http.MethodPut, "/setting/radius", nil, map[string]int{"radius_meters": radiusMeters})
}

// ReplaceIgnoreAreas は、プライベート範囲を、渡した一覧にすべて置き換える。
func (client *Client) ReplaceIgnoreAreas(ctx context.Context, userID string, areas []IgnoreArea) Response {
	return client.Do(ctx, userID, http.MethodPut, "/setting/ignores", nil, map[string][]IgnoreArea{"ignores": areas})
}

// PostLocation は、位置情報を更新し、近くのフレンドを取得する。
// 結果（ステータスコードなど）に、レスポンスの内容（近くのフレンドの人数など）を付けて返す。
func (client *Client) PostLocation(ctx context.Context, userID string, latitude float64, longitude float64) metrics.Result {
	response := client.Do(ctx, userID, http.MethodPost, "/location/post", nil,
		map[string]float64{"latitude": latitude, "longitude": longitude})

	result := response.Metric()
	if result.Succeeded() && result.ErrorKind == "" {
		var parsed struct {
			Shared  bool              `json:"shared"`
			Friends []json.RawMessage `json:"friends"`
		}
		if err := json.Unmarshal(response.Body, &parsed); err == nil {
			result.Location = &metrics.LocationInfo{Shared: parsed.Shared, NearbyFriends: len(parsed.Friends)}
		}
	}
	return result
}

// Read は、読み取りの操作を 1 つ実行する。
func (client *Client) Read(ctx context.Context, userID string, operation ReadOperation) Response {
	switch operation {
	case ReadFriendRequests:
		return client.Do(ctx, userID, http.MethodGet, "/friend/requests", nil, nil)
	case ReadRadius:
		return client.Do(ctx, userID, http.MethodGet, "/setting/radius", nil, nil)
	case ReadMe:
		return client.Do(ctx, userID, http.MethodGet, "/user/me", nil, nil)
	default:
		return client.Do(ctx, userID, http.MethodGet, "/friend/list", nil, nil)
	}
}
