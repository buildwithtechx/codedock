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
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999-0700",
		"2006-01-02T15:04:05-0700",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func extractLeadingTimestamp(line string) (time.Time, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return time.Time{}, false
	}
	fields := strings.Fields(trimmed)
	if len(fields) == 0 {
		return time.Time{}, false
	}
	if ts, ok := parseLogTime(fields[0]); ok {
		return ts, true
	}
	// Support classic journalctl/syslog short timestamps like "Dec 25 14:45:01".
	if len(fields) >= 3 {
		candidate := strings.Join(fields[:3], " ")
		if t, err := time.Parse(time.Stamp, candidate); err == nil {
			now := time.Now().UTC()
			ts := time.Date(now.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, time.UTC)
			if ts.After(now.Add(24 * time.Hour)) {
				ts = ts.AddDate(-1, 0, 0)
			}
			return ts, true
		}
	}
	return time.Time{}, false
}
