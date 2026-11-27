// Package identity は、モックユーザーの生成と、そのアクセストークンの署名を行う。
package identity

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
)

// User は、負荷テスト用のモックユーザー 1 人分。
type User struct {
	// Index は、0 から始まる通し番号。
	Index int

	// ID は、ユーザー ID（UUID v4）。JWT の sub になる。
	ID string

	// Username は、backend に登録するユーザー名。
	// 後から負荷テストのユーザーだと見分けられるよう、先頭に lt_ を付ける。
	Username string
}

// NewRunID は、乱数の種から、実行を区別する短い ID（16 進数 6 文字）を作る。
// ユーザー名に入れて、実行ごとにユーザー名が重ならないようにする。
func NewRunID(seed int64) string {
	return fmt.Sprintf("%06x", uint64(seed)&0xffffff)
}

// NewUsers は、モックユーザーを count 人作る。
// 同じ乱数（種）なら、同じユーザー ID・ユーザー名になる。
func NewUsers(count int, runID string, rng *rand.Rand) []User {
	users := make([]User, count)
	for index := range users {
		users[index] = User{
			Index: index,
			ID:    newUUID(rng),
			// backend のユーザー名の規則（英数字とアンダースコアの 3〜20 文字）に収める。
			Username: fmt.Sprintf("lt_%s_%05d", runID, index),
		}
	}
	return users
}

// newUUID は、乱数から UUID v4（小文字）を作る。
// backend は小文字の UUID だけを受け付けるので、必ず小文字にする。
func newUUID(rng *rand.Rand) string {
	var raw [16]byte
	binary.BigEndian.PutUint64(raw[0:8], rng.Uint64())
	binary.BigEndian.PutUint64(raw[8:16], rng.Uint64())

	raw[6] = (raw[6] & 0x0f) | 0x40 // バージョン 4
	raw[8] = (raw[8] & 0x3f) | 0x80 // バリアント

	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16])
}
