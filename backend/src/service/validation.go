package service

import (
	"regexp"
	"strings"

	"github.com/meecha/backend/model"
)

// userIDPattern は、小文字の UUID の形式。
var userIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// normalizeUserID は、クライアントから受け取ったユーザー ID を検証し、小文字に揃えて返す。
//
// フレンド関係は「ユーザー ID の辞書順」で保存しているので、
// 大文字小文字の違いで順序が変わらないよう、必ず小文字にそろえてから使う。
func normalizeUserID(userID string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(userID))
	if !userIDPattern.MatchString(normalized) {
		return "", model.NewInvalidArgument("user_id の形式が正しくありません")
	}
	return normalized, nil
}
