// Package world は、負荷テストの「世界」（ユーザー、フレンド関係、位置、設定）を作り、
// 対象の backend に登録する。
package world

import (
	"math"
	"math/rand/v2"

	"github.com/meecha/loadtest/config"
	"github.com/meecha/loadtest/geo"
	"github.com/meecha/loadtest/identity"
)

// Area は、プライベート範囲（円）。
type Area struct {
	Center       geo.Point
	RadiusMeters int
}

// Profile は、モックユーザー 1 人分の、最初の状態。
type Profile struct {
	User identity.User

	// Start は、最初の位置。EastMeters / NorthMeters は、動き回る範囲の中心からの距離（メートル）。
	Start       geo.Point
	EastMeters  float64
	NorthMeters float64

	// RadiusMeters は、設定する通知距離（メートル）。0 なら設定しない。
	RadiusMeters int

	// PrivateArea は、設定するプライベート範囲。nil なら設定しない。
	PrivateArea *Area
}

// Plan は、作る世界の設計図。
type Plan struct {
	Profiles []Profile
	Edges    []Edge
}

// PlanConfig は、世界の設計図を作るための設定。
type PlanConfig struct {
	RunID          string
	Users          int
	AverageFriends int

	// Center と AreaRadiusMeters は、ユーザーが動き回る範囲。
	Center           geo.Point
	AreaRadiusMeters float64

	Layout               string
	Clusters             int
	ClusterRadiusMeters  float64
	FriendDistanceMeters float64

	SetRadius       bool
	RadiusMinMeters int
	RadiusMaxMeters int

	PrivateRangeRatio   float64
	PrivateRadiusMeters int
}

// PlanConfigFrom は、全体の設定から、世界の設計図を作るための設定を取り出す。
func PlanConfigFrom(settings config.Config, runID string) PlanConfig {
	return PlanConfig{
		RunID:                runID,
		Users:                settings.Users,
		AverageFriends:       settings.AverageFriends,
		Center:               geo.Point{Latitude: settings.CenterLatitude, Longitude: settings.CenterLongitude},
		AreaRadiusMeters:     settings.AreaRadiusMeters,
		Layout:               settings.Layout,
		Clusters:             settings.Clusters,
		ClusterRadiusMeters:  settings.ClusterRadiusMeters,
		FriendDistanceMeters: settings.FriendDistanceMeters,
		SetRadius:            settings.SetRadius,
		RadiusMinMeters:      settings.RadiusMinMeters,
		RadiusMaxMeters:      settings.RadiusMaxMeters,
		PrivateRangeRatio:    settings.PrivateRangeRatio,
		PrivateRadiusMeters:  settings.PrivateRadiusMeters,
	}
}

// PlanFor は、設定（乱数の種を含む）から、世界の設計図を作る。
// 同じ設定なら、どのプロセスで作っても、同じ設計図になる（子プロセスが、親と同じユーザーを扱うため）。
func PlanFor(settings config.Config) Plan {
	rng := rand.New(rand.NewPCG(uint64(settings.Seed), 1))
	return BuildPlan(PlanConfigFrom(settings, identity.NewRunID(settings.Seed)), rng)
}

// BuildPlan は、世界の設計図を作る。同じ乱数（種）なら、同じ設計図になる。
func BuildPlan(planConfig PlanConfig, rng *rand.Rand) Plan {
	users := identity.NewUsers(planConfig.Users, planConfig.RunID, rng)

	var edges []Edge
	var positions []position
	if planConfig.Layout == config.LayoutFriendGroups {
		// フレンドが近くにいる世界にするため、先に位置を決めて、近くの人からフレンドを選ぶ。
		positions = placeUniform(planConfig, rng)
		edges = GenerateNearbyFriendEdges(positions, planConfig.AverageFriends, planConfig.FriendDistanceMeters, rng)
	} else {
		// フレンドと位置は、関係なく決める（フレンドは、離れている人も多い）。
		edges = GenerateFriendEdges(planConfig.Users, planConfig.AverageFriends, rng)
		positions = placeUsers(planConfig, rng)
	}

	profiles := make([]Profile, len(users))
	for index, user := range users {
		position := positions[index]
		profile := Profile{
			User:        user,
			EastMeters:  position.east,
			NorthMeters: position.north,
			Start:       geo.Offset(planConfig.Center, position.east, position.north),
		}
		if planConfig.SetRadius {
			// 最小と最大の間の整数を、一様に選ぶ（同じ値なら固定）。
			profile.RadiusMeters = planConfig.RadiusMinMeters +
				rng.IntN(planConfig.RadiusMaxMeters-planConfig.RadiusMinMeters+1)
		}
		// 最初の位置を中心に、プライベート範囲を作る。そのユーザーは、最初は範囲の中から始まる。
		if rng.Float64() < planConfig.PrivateRangeRatio {
			profile.PrivateArea = &Area{Center: profile.Start, RadiusMeters: planConfig.PrivateRadiusMeters}
		}
		profiles[index] = profile
	}
	return Plan{Profiles: profiles, Edges: edges}
}

// position は、動き回る範囲の中心からの位置（メートル）。
type position struct {
	east  float64
	north float64
}

// placeUsers は、配置の種類（uniform か clustered）に応じて、全ユーザーの最初の位置を決める。
// friend-groups は、フレンドを位置から選ぶので、BuildPlan が別に扱う。
func placeUsers(planConfig PlanConfig, rng *rand.Rand) []position {
	if planConfig.Layout == config.LayoutClustered {
		return placeClustered(planConfig, rng)
	}
	return placeUniform(planConfig, rng)
}

// placeUniform は、動き回る範囲の中に、一様にばらまく。
func placeUniform(planConfig PlanConfig, rng *rand.Rand) []position {
	positions := make([]position, planConfig.Users)
	for index := range positions {
		east, north := geo.RandomOffsetInDisk(planConfig.AreaRadiusMeters, rng)
		positions[index] = position{east: east, north: north}
	}
	return positions
}

// placeClustered は、ランダムな場所にいくつかの密集地を作り、ユーザーをそのどれかに集める。
func placeClustered(planConfig PlanConfig, rng *rand.Rand) []position {
	centers := make([]position, planConfig.Clusters)
	for index := range centers {
		east, north := geo.RandomOffsetInDisk(planConfig.AreaRadiusMeters, rng)
		centers[index] = position{east: east, north: north}
	}

	positions := make([]position, planConfig.Users)
	for index := range positions {
		center := centers[rng.IntN(len(centers))]
		east, north := geo.RandomOffsetInDisk(planConfig.ClusterRadiusMeters, rng)
		positions[index] = clampToArea(position{east: center.east + east, north: center.north + north}, planConfig.AreaRadiusMeters)
	}
	return positions
}

// clampToArea は、位置が動き回る範囲の外に出ていたら、範囲の縁まで戻す。
func clampToArea(point position, areaRadiusMeters float64) position {
	distance := math.Hypot(point.east, point.north)
	if distance <= areaRadiusMeters || distance == 0 {
		return point
	}
	scale := areaRadiusMeters / distance
	return position{east: point.east * scale, north: point.north * scale}
}
