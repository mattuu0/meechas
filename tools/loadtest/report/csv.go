package report

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// CSV は、時系列を、CSV にする。表計算ソフトで、自分でグラフを描いたり、集計したりするために使う。
//
// 列: second（開始からの秒）、requests、rps、failed、error_rate、p50_ms、p95_ms、p99_ms、
// および、出現した HTTP ステータスコードごとの件数（status_200 など）。
func CSV(report *Report) string {
	// 出現したステータスコードを、すべての行で同じ列にするため、先に集める。
	statusSet := map[string]bool{}
	for _, point := range report.Series {
		for status := range point.StatusCounts {
			statusSet[status] = true
		}
	}
	statuses := make([]string, 0, len(statusSet))
	for status := range statusSet {
		statuses = append(statuses, status)
	}
	sort.Strings(statuses)

	var builder strings.Builder
	header := []string{"second", "requests", "rps", "failed", "error_rate", "p50_ms", "p95_ms", "p99_ms"}
	for _, status := range statuses {
		header = append(header, "status_"+status)
	}
	builder.WriteString(strings.Join(header, ",") + "\n")

	for _, point := range report.Series {
		row := []string{
			strconv.Itoa(point.Second),
			strconv.FormatUint(point.Requests, 10),
			fmt.Sprintf("%.2f", point.RequestsPerSecond),
			strconv.FormatUint(point.Failed, 10),
			fmt.Sprintf("%.4f", point.ErrorRate),
			fmt.Sprintf("%.2f", point.P50Millis),
			fmt.Sprintf("%.2f", point.P95Millis),
			fmt.Sprintf("%.2f", point.P99Millis),
		}
		for _, status := range statuses {
			row = append(row, strconv.FormatUint(point.StatusCounts[status], 10))
		}
		builder.WriteString(strings.Join(row, ",") + "\n")
	}
	return builder.String()
}
