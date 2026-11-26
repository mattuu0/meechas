package service

import (
	"math"
	"testing"

	"github.com/meecha/backend/model"
)

// TestDistanceMeters は、既知の距離と大きく外れていないことを確認する。
func TestDistanceMeters(test *testing.T) {
	// 北緯 35 度で経度が 0.001 度違うと、約 91.2 メートル離れる。
	got := distanceMeters(35.0, 139.0, 35.0, 139.001)
	if math.Abs(got-91.2) > 1.0 {
		test.Errorf("約 91.2m を期待しましたが、%.2fm でした", got)
	}

	// 同じ地点なら距離は 0。
	if got := distanceMeters(35.0, 139.0, 35.0, 139.0); got != 0 {
		test.Errorf("同じ地点の距離は 0 を期待しましたが、%.2fm でした", got)
	}
}

// TestIsInsideAnyIgnoreArea は、除外範囲の内外の判定を確認する。
func TestIsInsideAnyIgnoreArea(test *testing.T) {
	// 中心から約 91m 離れた地点を使う。
	areas := []model.IgnoreArea{{Latitude: 35.0, Longitude: 139.0, RadiusMeters: 100}}

	testCases := []struct {
		name  string
		areas []model.IgnoreArea
		want  bool
	}{
		{name: "半径内なら true", areas: areas, want: true},
		{name: "半径外なら false", areas: []model.IgnoreArea{{Latitude: 35.0, Longitude: 139.0, RadiusMeters: 50}}, want: false},
		{name: "除外範囲がなければ false", areas: nil, want: false},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			got := isInsideAnyIgnoreArea(35.0, 139.001, testCase.areas)
			if got != testCase.want {
				test.Errorf("%v を期待しましたが、%v でした", testCase.want, got)
			}
		})
	}
}
