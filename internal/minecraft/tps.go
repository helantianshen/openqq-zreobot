// 解析 tick query 回包并计算估算 TPS
package minecraft

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const tickNumber = `([0-9]+(?:\.[0-9]+)?)`

var (
	targetRatePattern = regexp.MustCompile(`Target tick rate:\s*` + tickNumber)
	averageMSPattern  = regexp.MustCompile(`Average time per tick:\s*` + tickNumber + `ms`)
	targetMSPattern   = regexp.MustCompile(`\(Target:\s*` + tickNumber + `ms\)`)
	percentilePattern = regexp.MustCompile(`P50:\s*` + tickNumber + `ms[,\s]+P95:\s*` + tickNumber + `ms[,\s]+P99:\s*` + tickNumber + `ms`)
)

func tickReply(_ commandArguments, raw string) (commandReply, error) {
	if strings.HasPrefix(raw, "Unknown or incomplete command") || strings.HasPrefix(raw, "Unknown command") {
		return commandReply{}, ErrTickQueryUnsupported
	}
	rate, rateOK := tickValue(targetRatePattern, raw)
	average, averageOK := tickValue(averageMSPattern, raw)
	state := tickState(raw)
	if !rateOK || rate <= 0 || !averageOK || state == "" {
		return commandReply{}, fmt.Errorf("%w，回包 %q", ErrTickQueryResponse, raw)
	}
	targetMS, ok := tickValue(targetMSPattern, raw)
	if !ok {
		targetMS = 1000 / rate
	}

	var text strings.Builder
	fmt.Fprintf(&text, "运行状态：%s\n目标速率：%.1f TPS\n平均 MSPT：%.2f ms（目标 %.2f ms）", state, rate, average, targetMS)
	if state == "正常" || state == "落后于目标" {
		estimated := rate
		if average > 1000/rate {
			estimated = 1000 / average
		}
		fmt.Fprintf(&text, "\n估算 TPS：%.1f", estimated)
	}
	if match := percentilePattern.FindStringSubmatch(raw); match != nil {
		fmt.Fprintf(&text, "\nP50 %s ms / P95 %s ms / P99 %s ms", match[1], match[2], match[3])
	}
	return commandReply{text: text.String()}, nil
}

func tickValue(pattern *regexp.Regexp, raw string) (float64, bool) {
	match := pattern.FindStringSubmatch(raw)
	if match == nil {
		return 0, false
	}
	value, err := strconv.ParseFloat(match[1], 64)
	return value, err == nil
}

func tickState(raw string) string {
	switch {
	case strings.Contains(raw, "The game is frozen"):
		return "冻结"
	case strings.Contains(raw, "The game is sprinting"):
		return "冲刺"
	case strings.Contains(raw, "can't keep up"):
		return "落后于目标"
	case strings.Contains(raw, "running normally"), strings.Contains(raw, "runs normally"):
		return "正常"
	default:
		return ""
	}
}
