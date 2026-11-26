// Package model は DB のテーブルと、アプリ共通のエラーを定義する。
package model

import (
	"errors"
	"time"
)

// Identity は、外部の認証基盤（Firebase など）のアカウントと、
// meecha 内部のユーザー ID の対応表。
//
// 外部の ID を主キーにせず、内部で発行した UserID を別に持つことで、
// 認証基盤を変更・追加しても、ユーザー ID（= backend 側のデータの持ち主）が変わらない。
type Identity struct {
	ID uint `gorm:"primaryKey"`

	// UserID は meecha 内部のユーザー ID。DB が UUID を自動で発行する。
	// JWT の sub に入り、backend ではこの値でユーザーを識別する。
	UserID string `gorm:"type:uuid;not null;uniqueIndex;default:gen_random_uuid()"`

	// Provider は認証基盤の名前（"firebase" など）。
	Provider string `gorm:"not null;uniqueIndex:idx_identity_provider_uid"`

	// ProviderUID は、その認証基盤の中でのユーザー ID。
	ProviderUID string `gorm:"not null;uniqueIndex:idx_identity_provider_uid"`

	CreatedAt time.Time
}

// アプリ共通のエラーの種類。HTTP のステータスコードへの変換は middlewares が行う。
var (
	// ErrInvalidArgument は、入力値が不正であること（HTTP 400）。
	ErrInvalidArgument = errors.New("リクエストの内容が正しくありません")

	// ErrUnauthorized は、認証に失敗したこと（HTTP 401）。
	ErrUnauthorized = errors.New("認証に失敗しました")
)

// appError は、エラーの種類と、利用者に見せるメッセージをセットで持つエラー。
type appError struct {
	kind    error
	message string
}

// Error は利用者に返すメッセージを返す。
func (appErr *appError) Error() string {
	return appErr.message
}

// Is は errors.Is による種類の判定を可能にする。
func (appErr *appError) Is(target error) bool {
	return target == appErr.kind
}

// NewInvalidArgument は、メッセージ付きの「入力値が不正」エラーを作る。
func NewInvalidArgument(message string) error {
	return &appError{kind: ErrInvalidArgument, message: message}
}

// NewUnauthorized は、メッセージ付きの「認証失敗」エラーを作る。
func NewUnauthorized(message string) error {
	return &appError{kind: ErrUnauthorized, message: message}
}
