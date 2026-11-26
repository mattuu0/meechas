package model

import "errors"

// アプリ全体で共通のエラーの種類。
//
// service と repository はこのエラーを返し、HTTP のステータスコードへの変換は
// middlewares の ErrorHandler がまとめて行う。
// こうすることで、下の層が HTTP を意識しなくて済む。
var (
	// ErrNotFound は、対象のデータが存在しないことを表す（HTTP 404）。
	ErrNotFound = errors.New("見つかりません")

	// ErrConflict は、すでに存在していて作れないことを表す（HTTP 409）。
	ErrConflict = errors.New("すでに存在します")

	// ErrInvalidArgument は、入力値が不正であることを表す（HTTP 400）。
	ErrInvalidArgument = errors.New("リクエストの内容が正しくありません")
)

// appError は、エラーの種類（kind）と、利用者に見せるメッセージをセットで持つエラー。
type appError struct {
	kind    error  // ErrNotFound などの種類
	message string // 利用者に返すメッセージ
}

// Error は利用者に返すメッセージを返す。
func (appErr *appError) Error() string {
	return appErr.message
}

// Is は errors.Is(err, ErrNotFound) のような種類の判定を可能にする。
func (appErr *appError) Is(target error) bool {
	return target == appErr.kind
}

// NewNotFound は、メッセージ付きの「見つからない」エラーを作る。
func NewNotFound(message string) error {
	return &appError{kind: ErrNotFound, message: message}
}

// NewConflict は、メッセージ付きの「すでに存在する」エラーを作る。
func NewConflict(message string) error {
	return &appError{kind: ErrConflict, message: message}
}

// NewInvalidArgument は、メッセージ付きの「入力値が不正」エラーを作る。
func NewInvalidArgument(message string) error {
	return &appError{kind: ErrInvalidArgument, message: message}
}
