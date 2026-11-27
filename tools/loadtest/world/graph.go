package world

import (
	"math/rand/v2"
)

// Edge は、フレンド関係 1 組。申請を送る側（Requester）と、承認する側（Accepter）のユーザー番号。
type Edge struct {
	Requester int
	Accepter  int
}

// GenerateFriendEdges は、ランダムなフレンド関係を作る。
//
// 1 人あたりの平均人数が averageFriends になるよう、userCount*averageFriends/2 組の関係を、
// 同じ組が重ならず、自分自身とも組まないように選ぶ。
// 組の数が、作れる組の最大数を超えるときは、最大数までにする。
func GenerateFriendEdges(userCount int, averageFriends int, rng *rand.Rand) []Edge {
	maxPairs := userCount * (userCount - 1) / 2
	wanted := min(userCount*averageFriends/2, maxPairs)
	if wanted <= 0 {
		return []Edge{}
	}

	// 組の多くを使うときは、ランダムに選び続けると、重複を避けるのに時間がかかる。
	// そのときは、すべての組を作ってから、シャッフルして先頭を取る。
	if wanted*2 > maxPairs {
		return pickFromAllPairs(userCount, wanted, rng)
	}
	return pickRandomPairs(userCount, wanted, rng)
}

func pickFromAllPairs(userCount int, wanted int, rng *rand.Rand) []Edge {
	pairs := make([]Edge, 0, userCount*(userCount-1)/2)
	for first := 0; first < userCount; first++ {
		for second := first + 1; second < userCount; second++ {
			pairs = append(pairs, orient(first, second, rng))
		}
	}
	rng.Shuffle(len(pairs), func(left int, right int) { pairs[left], pairs[right] = pairs[right], pairs[left] })
	return pairs[:wanted]
}

func pickRandomPairs(userCount int, wanted int, rng *rand.Rand) []Edge {
	type pair struct{ low, high int }
	seen := make(map[pair]bool, wanted)
	edges := make([]Edge, 0, wanted)

	for len(edges) < wanted {
		first := rng.IntN(userCount)
		second := rng.IntN(userCount)
		if first == second {
			continue
		}
		key := pair{low: min(first, second), high: max(first, second)}
		if seen[key] {
			continue
		}
		seen[key] = true
		edges = append(edges, orient(first, second, rng))
	}
	return edges
}

// orient は、2 人のうち、どちらが申請を送る側かを、ランダムに決める。
func orient(first int, second int, rng *rand.Rand) Edge {
	if rng.IntN(2) == 0 {
		return Edge{Requester: first, Accepter: second}
	}
	return Edge{Requester: second, Accepter: first}
}
