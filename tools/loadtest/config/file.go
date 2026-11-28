package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// SaveFile は、設定を、JSON ファイルに書き出す。
// 形式は、レポート (report.json) の config と同じ。そのため、過去のレポートの設定も、そのまま読み込める。
//
// 乱数の種が 0（自動）のときは、新しく決めた種を書き込む。
// ファイルに種が残るので、そのファイルから実行すれば、いつでも同じユーザー・関係・動きを再現できる。
// 書き込んだ種は、戻り値の設定に入っている。
func SaveFile(path string, settings Config) (Config, error) {
	settings = settings.WithSeed()
	encoded, err := json.MarshalIndent(settings.Snapshot(), "", "  ")
	if err != nil {
		return settings, err
	}
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return settings, err
		}
	}
	return settings, os.WriteFile(path, append(encoded, '\n'), 0o644)
}

// LoadFile は、JSON ファイルから、設定を読み込む。
// ファイルにない項目は、初期値のままになる。保存した設定ファイルのほか、レポート (report.json) も読み込める。
func LoadFile(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("設定ファイルを読み込めません: %w", err)
	}

	// レポート (report.json) の場合は、設定が "config" の中に入っているので、そこを読む。
	var report struct {
		Config json.RawMessage `json:"config"`
	}
	if json.Unmarshal(content, &report) == nil && len(report.Config) > 0 {
		content = report.Config
	}

	snapshot := Default().Snapshot()
	if err := json.Unmarshal(content, &snapshot); err != nil {
		return Config{}, fmt.Errorf("設定ファイル %s を解析できません: %w", path, err)
	}

	settings, err := snapshot.toConfig()
	if err != nil {
		return Config{}, fmt.Errorf("設定ファイル %s: %w", path, err)
	}
	settings.ConfigFile = path
	return settings, nil
}

// toConfig は、記録された設定 (時間が文字列) を、設定に戻す。
func (snapshot Snapshot) toConfig() (Config, error) {
	settings := Default()

	durations := []struct {
		name   string
		text   string
		target *time.Duration
	}{
		{"token_ttl", snapshot.TokenTTL, &settings.TokenTTL},
		{"interval", snapshot.Interval, &settings.Interval},
		{"duration", snapshot.Duration, &settings.Duration},
		{"ramp_up", snapshot.RampUp, &settings.RampUp},
		{"step_duration", snapshot.StepDuration, &settings.StepDuration},
		{"step_max_p95", snapshot.StepMaxP95, &settings.StepMaxP95},
		{"request_timeout", snapshot.RequestTimeout, &settings.RequestTimeout},
		{"progress_interval", snapshot.ProgressInterval, &settings.ProgressInterval},
	}
	for _, item := range durations {
		parsed, err := time.ParseDuration(item.text)
		if err != nil {
			return Config{}, fmt.Errorf("%s が時間として読み取れません (例: \"30s\"): %q", item.name, item.text)
		}
		*item.target = parsed
	}

	settings.Target = snapshot.Target
	settings.PrivateKeyPath = snapshot.PrivateKeyPath
	settings.Issuer = snapshot.Issuer
	settings.Audience = snapshot.Audience
	settings.ClientIPHeader = snapshot.ClientIPHeader
	settings.Mode = snapshot.Mode
	settings.StepStartUsers = snapshot.StepStartUsers
	settings.StepUsers = snapshot.StepUsers
	settings.StepMaxErrorRate = snapshot.StepMaxErrorRate
	settings.StepMinThroughput = snapshot.StepMinThroughput
	settings.MaxRPSPerProcess = snapshot.MaxRPSPerProcess
	settings.MaxProcesses = snapshot.MaxProcesses
	settings.Users = snapshot.Users
	settings.AverageFriends = snapshot.AverageFriends
	settings.CenterLatitude = snapshot.CenterLatitude
	settings.CenterLongitude = snapshot.CenterLongitude
	settings.AreaRadiusMeters = snapshot.AreaRadiusMeters
	settings.SpeedMetersPerSecond = snapshot.SpeedMetersPerSecond
	settings.Layout = snapshot.Layout
	settings.Clusters = snapshot.Clusters
	settings.ClusterRadiusMeters = snapshot.ClusterRadiusMeters
	settings.FriendDistanceMeters = snapshot.FriendDistanceMeters
	settings.RadiusMinMeters = snapshot.RadiusMinMeters
	settings.RadiusMaxMeters = snapshot.RadiusMaxMeters
	settings.PrivateRadiusMeters = snapshot.PrivateRadiusMeters
	settings.ExtraRequestRatio = snapshot.ExtraRequestRatio
	settings.PrivateRangeRatio = snapshot.PrivateRangeRatio
	settings.SetRadius = snapshot.SetRadius
	settings.Seed = snapshot.Seed
	settings.SetupMode = snapshot.SetupMode
	settings.SnapshotFile = snapshot.SnapshotFile
	settings.SetupConcurrency = snapshot.SetupConcurrency
	settings.MaxSetupFailureRatio = snapshot.MaxSetupFailureRatio
	settings.OutputDir = snapshot.OutputDir
	return settings, nil
}
