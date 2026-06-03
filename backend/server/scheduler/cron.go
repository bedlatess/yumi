// Package scheduler runs WorkerJobs on their declared schedules. Schedules
// can be either "@every Ns|Nm|Nh" or a standard 5-field cron expression
// (minute hour day-of-month month day-of-week) using the operators *,
// */N, a-b, and a,b,c. All times are server-local.
package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Schedule is the parsed form of one schedule string.
type Schedule struct {
	Every time.Duration // non-zero when expression starts with @every

	// Cron fields are populated when Every == 0. Each set holds the
	// permitted integer values; len(set) == 0 means "any".
	minute     map[int]struct{}
	hour       map[int]struct{}
	dom        map[int]struct{}
	month      map[int]struct{}
	dayOfWeek  map[int]struct{}
	cronSource string
}

// Parse accepts "@every <duration>" (e.g. "@every 30s") or a 5-field cron.
func Parse(expr string) (*Schedule, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("empty schedule")
	}

	if strings.HasPrefix(expr, "@every ") {
		raw := strings.TrimSpace(strings.TrimPrefix(expr, "@every"))
		dur, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("@every duration: %w", err)
		}
		if dur < 30*time.Second {
			return nil, fmt.Errorf("@every duration must be >= 30s")
		}
		return &Schedule{Every: dur}, nil
	}

	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return nil, fmt.Errorf("cron expression must have 5 fields (got %d)", len(fields))
	}

	min, err := parseField(fields[0], 0, 59)
	if err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	hour, err := parseField(fields[1], 0, 23)
	if err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	dom, err := parseField(fields[2], 1, 31)
	if err != nil {
		return nil, fmt.Errorf("day-of-month: %w", err)
	}
	month, err := parseField(fields[3], 1, 12)
	if err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	dow, err := parseField(fields[4], 0, 6)
	if err != nil {
		return nil, fmt.Errorf("day-of-week: %w", err)
	}

	return &Schedule{
		minute:     min,
		hour:       hour,
		dom:        dom,
		month:      month,
		dayOfWeek:  dow,
		cronSource: expr,
	}, nil
}

// parseField turns one cron field into a set of allowed integers, or an
// empty map meaning "any value within [min,max]".
func parseField(field string, min, max int) (map[int]struct{}, error) {
	if field == "*" {
		return map[int]struct{}{}, nil
	}
	out := map[int]struct{}{}
	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		// step: */N or a-b/N or a/N
		stepStr := ""
		if i := strings.Index(part, "/"); i >= 0 {
			stepStr = part[i+1:]
			part = part[:i]
		}
		step := 1
		if stepStr != "" {
			n, err := strconv.Atoi(stepStr)
			if err != nil || n <= 0 {
				return nil, fmt.Errorf("invalid step %q", stepStr)
			}
			step = n
		}

		var lo, hi int
		switch {
		case part == "*":
			lo, hi = min, max
		case strings.Contains(part, "-"):
			pieces := strings.SplitN(part, "-", 2)
			a, errA := strconv.Atoi(pieces[0])
			b, errB := strconv.Atoi(pieces[1])
			if errA != nil || errB != nil {
				return nil, fmt.Errorf("invalid range %q", part)
			}
			lo, hi = a, b
		default:
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil, fmt.Errorf("invalid number %q", part)
			}
			lo, hi = n, n
		}
		if lo < min || hi > max || lo > hi {
			return nil, fmt.Errorf("out of range %d-%d (allowed %d-%d)", lo, hi, min, max)
		}
		for v := lo; v <= hi; v += step {
			out[v] = struct{}{}
		}
	}
	return out, nil
}

// Next returns the first time AFTER `from` that the schedule fires.
// For @every, it's simply from + duration (truncated to second precision).
// For cron, we step minute-by-minute until match, capped at 4 years.
func (s *Schedule) Next(from time.Time) time.Time {
	if s == nil {
		return time.Time{}
	}
	if s.Every > 0 {
		return from.Add(s.Every).Truncate(time.Second)
	}

	// Walk forward minute-by-minute. 4-year cap defends against impossible
	// expressions (e.g. minute=0 hour=0 dom=31 month=2).
	t := from.Add(time.Minute).Truncate(time.Minute)
	deadline := t.Add(4 * 365 * 24 * time.Hour)
	for t.Before(deadline) {
		if s.matches(t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}
}

func (s *Schedule) matches(t time.Time) bool {
	if !inSet(s.month, int(t.Month())) {
		return false
	}
	if !inSet(s.dom, t.Day()) {
		return false
	}
	if !inSet(s.dayOfWeek, int(t.Weekday())) {
		return false
	}
	if !inSet(s.hour, t.Hour()) {
		return false
	}
	if !inSet(s.minute, t.Minute()) {
		return false
	}
	return true
}

func inSet(set map[int]struct{}, v int) bool {
	if len(set) == 0 {
		return true
	}
	_, ok := set[v]
	return ok
}
