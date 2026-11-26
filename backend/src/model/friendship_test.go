package model

import "testing"

const (
	smallerID = "00000000-0000-0000-0000-000000000001"
	largerID  = "ffffffff-ffff-ffff-ffff-ffffffffffff"
)

// TestNewFriendship は、申請の向きに関わらず、2 人のユーザー ID が辞書順に並ぶことを確認する。
func TestNewFriendship(test *testing.T) {
	testCases := []struct {
		name        string
		requesterID string
		addresseeID string
	}{
		{name: "小さい ID の人が申請", requesterID: smallerID, addresseeID: largerID},
		{name: "大きい ID の人が申請", requesterID: largerID, addresseeID: smallerID},
	}

	for _, testCase := range testCases {
		test.Run(testCase.name, func(test *testing.T) {
			friendship := NewFriendship(testCase.requesterID, testCase.addresseeID)

			if friendship.UserLowID != smallerID || friendship.UserHighID != largerID {
				test.Errorf("辞書順に並ぶことを期待しましたが、low=%s high=%s でした", friendship.UserLowID, friendship.UserHighID)
			}
			if friendship.RequesterID != testCase.requesterID {
				test.Errorf("申請者が %s であることを期待しましたが、%s でした", testCase.requesterID, friendship.RequesterID)
			}
			if friendship.AddresseeID() != testCase.addresseeID {
				test.Errorf("申請の受け手が %s であることを期待しましたが、%s でした", testCase.addresseeID, friendship.AddresseeID())
			}
			if friendship.Status != FriendshipStatusPending {
				test.Errorf("申請中の状態で作られることを期待しましたが、%s でした", friendship.Status)
			}
		})
	}
}

// TestFriendship_OtherUserID は、自分から見た相手の ID が正しく取れることを確認する。
func TestFriendship_OtherUserID(test *testing.T) {
	friendship := NewFriendship(smallerID, largerID)

	if got := friendship.OtherUserID(smallerID); got != largerID {
		test.Errorf("相手は %s のはずが、%s でした", largerID, got)
	}
	if got := friendship.OtherUserID(largerID); got != smallerID {
		test.Errorf("相手は %s のはずが、%s でした", smallerID, got)
	}
}
