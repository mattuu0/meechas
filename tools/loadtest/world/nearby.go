package world

import (
	"math"
	"math/rand/v2"
)

// GenerateNearbyFriendEdges は、位置が近い人同士を、フレンドにする。
//
// 実際のフレンドは、近くにいることが多い（家族、同じ学校や職場など）。
// フレンドがまったく近くにいない世界では、「近くのフレンドを探す」処理が、ほとんど動かないので、
// 負荷として意味がない。そこで、位置から、フレンドを選ぶ。
//
// 1 人ずつ順番に、maxDistanceMeters 以内にいる人の中から、ランダムに 1 人を選んでフレンドにする。
// これを、全体で userCount*averageFriends/2 組になるまで、繰り返す。
// 範囲内に、まだフレンドでない人がいなければ、範囲の外から、いちばん近い人を選ぶ。
func GenerateNearbyFriendEdges(positions []position, averageFriends int, maxDistanceMeters float64, rng *rand.Rand) []Edge {
	userCount := len(positions)
	maxPairs := userCount * (userCount - 1) / 2
	wanted := min(userCount*averageFriends/2, maxPairs)
	if wanted <= 0 {
		return []Edge{}
	}

	index := newGridIndex(positions, maxDistanceMeters)
	type pair struct{ low, high int }
	connected := make(map[pair]bool, wanted)
	edges := make([]Edge, 0, wanted)

	connect := func(first int, second int) {
		connected[pair{low: min(first, second), high: max(first, second)}] = true
		edges = append(edges, orient(first, second, rng))
	}
	isConnected := func(first int, second int) bool {
		return connected[pair{low: min(first, second), high: max(first, second)}]
	}

	// 全員を、ランダムな順番で何周もして、1 周ごとに、全員が 1 組ずつ作る。
	for len(edges) < wanted {
		addedInRound := 0
		for _, user := range rng.Perm(userCount) {
			if len(edges) >= wanted {
				break
			}

			var candidates []int
			for _, other := range index.near(positions, user) {
				if !isConnected(user, other) {
					candidates = append(candidates, other)
				}
			}
			var chosen int
			switch {
			case len(candidates) > 0:
				chosen = candidates[rng.IntN(len(candidates))]
			default:
				var found bool
				chosen, found = nearestUnconnected(positions, user, isConnected)
				if !found {
					continue // この人は、全員とフレンドになっている
				}
			}
			connect(user, chosen)
			addedInRound++
		}
		if addedInRound == 0 {
			break // これ以上、作れる組がない
		}
	}
	return edges
}

// nearestUnconnected は、user から最も近い、まだフレンドでない人を返す。
func nearestUnconnected(positions []position, user int, isConnected func(int, int) bool) (int, bool) {
	best, bestDistance := -1, math.MaxFloat64
	for other := range positions {
		if other == user || isConnected(user, other) {
			continue
		}
		if distance := distanceBetween(positions[user], positions[other]); distance < bestDistance {
			best, bestDistance = other, distance
		}
	}
	return best, best >= 0
}

func distanceBetween(first position, second position) float64 {
	return math.Hypot(first.east-second.east, first.north-second.north)
}

// gridIndex は、位置を升目に分けて、「近くにいる人」を素早く探すための索引。
type gridIndex struct {
	cellSize float64
	cells    map[[2]int][]int
}

func newGridIndex(positions []position, cellSize float64) *gridIndex {
	index := &gridIndex{cellSize: cellSize, cells: map[[2]int][]int{}}
	for user, point := range positions {
		cell := index.cellOf(point)
		index.cells[cell] = append(index.cells[cell], user)
	}
	return index
}

func (index *gridIndex) cellOf(point position) [2]int {
	return [2]int{int(math.Floor(point.east / index.cellSize)), int(math.Floor(point.north / index.cellSize))}
}

// near は、user から、升目の大きさ（= 距離の上限）以内にいる、他の人の一覧を返す。
func (index *gridIndex) near(positions []position, user int) []int {
	center := index.cellOf(positions[user])

	var neighbors []int
	for deltaEast := -1; deltaEast <= 1; deltaEast++ {
		for deltaNorth := -1; deltaNorth <= 1; deltaNorth++ {
			for _, other := range index.cells[[2]int{center[0] + deltaEast, center[1] + deltaNorth}] {
				if other != user && distanceBetween(positions[user], positions[other]) <= index.cellSize {
					neighbors = append(neighbors, other)
				}
			}
		}
	}
	return neighbors
}
