package apps

import (
	"strings"
	"time"
)

type logWindowResult struct {
	Logs           string `json:"logs"`
	Truncated      bool   `json:"truncated"`
	FirstTimestamp string `json:"firstTimestamp,omitempty"`
	LastTimestamp  string `json:"lastTimestamp,omitempty"`
}

func filterLogWindow(raw, sinceRaw, untilRaw string) logWindowResult {
	res := logWindowResult{Logs: raw}
	if raw == "" {
		return res
	}
	since, hasSince := parseLogTime(sinceRaw)
	until, hasUntil := parseLogTime(untilRaw)

	lines := strings.Split(raw, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		ts, hasTS := extractLeadingTimestamp(line)
		if hasTS {
			if hasSince && ts.Before(since) {
				res.Truncated = true
				continue
			}
			if hasUntil && ts.After(until) {
				res.Truncated = true
				continue
			}
			formatted := ts.UTC().Format(time.RFC3339Nano)
			if res.FirstTimestamp == "" {
				res.FirstTimestamp = formatted
			}
			res.LastTimestamp = formatted
		}
		kept = append(kept, line)
	}
	res.Logs = strings.Join(kept, "\n")
	return res
}

func parseLogTime(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func extractLeadingTimestamp(line string) (time.Time, bool) {
	fields := strings.SplitN(strings.TrimSpace(line), " ", 2)
	if len(fields) == 0 || fields[0] == "" {
		return time.Time{}, false
	}
	return parseLogTime(fields[0])
}
