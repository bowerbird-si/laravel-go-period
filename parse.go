package period

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	isoDuration = regexp.MustCompile(`^P(?:(\d{1,8})Y)?(?:(\d{1,8})M)?(?:(\d{1,8})W)?(?:(\d{1,8})D)?(?:T(?:(\d{1,8})H)?(?:(\d{1,8})M)?(?:(\d{1,8})(?:\.(\d{1,6}))?S)?(?:(\d{1,6})F)?)?$`)
	extended    = regexp.MustCompile(`^P(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(\.\d{1,6})?$`)
	relative    = regexp.MustCompile(`(?i)^([+-]?\d{1,8})\s*(year|month|week|day|hour|minute|second|microsecond)s?`)
	clock       = regexp.MustCompile(`^([+-]?)(\d{1,8}):(\d{1,8})(?::(\d{1,8}))?(?:\.(\d{1,6}))?$`)
	digits      = regexp.MustCompile(`[0-9]+`)
)

func number(s string) int { n, _ := strconv.Atoi(s); return n }
func clockPart(h, m, s, us int) (time.Duration, error) {
	n := int64(h)*3600 + int64(m)*60 + int64(s)
	if n > 9223372035 || n < -9223372035 {
		return 0, ErrLimit
	}
	return time.Duration(n)*time.Second + time.Duration(us)*time.Microsecond, nil
}

// DurationFromISO implements Duration::fromIsoString. Parse ISO duration components including fractional seconds.
func DurationFromISO(s string) (Duration, error) {
	if len(s) > 256 {
		return Duration{}, ErrLimit
	}
	s = extended.ReplaceAllString(s, "P${1}Y${2}M${3}DT${4}H${5}M${6}${7}S")
	v := isoDuration.FindStringSubmatch(s)
	if v == nil || s == "P" || strings.HasSuffix(s, "T") || v[8] != "" && v[9] != "" {
		return Duration{}, ErrFormat
	}
	us := number((v[8] + "000000")[:6]) + number(v[9])
	c, err := clockPart(number(v[5]), number(v[6]), number(v[7]), us)
	return Duration{number(v[1]), number(v[2]), number(v[3])*7 + number(v[4]), c}, err
}

// DurationFromChrono implements Duration::fromChronoString. Parse minutes and seconds with optional hours and fractional seconds.
func DurationFromChrono(s string) (Duration, error) { return parseClock(s, true) }

// DurationFromTime implements Duration::fromTimeString. Parse hours and minutes with optional seconds and fractional seconds.
func DurationFromTime(s string) (Duration, error) { return parseClock(s, false) }
func parseClock(s string, chrono bool) (Duration, error) {
	v := clock.FindStringSubmatch(s)
	if v == nil || !chrono && v[4] == "" && v[5] != "" {
		return Duration{}, ErrFormat
	}
	h, m, sec := number(v[2]), number(v[3]), number(v[4])
	if chrono && v[4] == "" {
		h, m, sec = 0, h, m
	}
	c, err := clockPart(h, m, sec, number((v[5] + "000000")[:6]))
	if v[1] == "-" {
		c = -c
	}
	return Duration{Clock: c}, err
}

// DurationFromDateString implements Duration::fromDateString.
func DurationFromDateString(s string) (Duration, error) {
	if len(s) > 4096 {
		return Duration{}, ErrLimit
	}
	var d Duration
	for i := 0; ; i++ {
		s = strings.TrimSpace(s)
		if s == "" && i > 0 {
			return d, nil
		}
		if i >= 64 {
			return Duration{}, ErrLimit
		}
		v := relative.FindStringSubmatch(s)
		if v == nil {
			return Duration{}, ErrFormat
		}
		n := number(v[1])
		if n > 10000000 || n < -10000000 {
			return Duration{}, ErrLimit
		}
		var delta time.Duration
		switch strings.ToLower(v[2]) {
		case "year":
			d.Years += n
		case "month":
			d.Months += n
		case "week":
			if n > 1000000 || n < -1000000 {
				return Duration{}, ErrLimit
			}
			d.Days += n * 7
		case "day":
			d.Days += n
		case "hour", "minute", "second", "microsecond":
			unit := map[string]time.Duration{"hour": time.Hour, "minute": time.Minute, "second": time.Second, "microsecond": time.Microsecond}[strings.ToLower(v[2])]
			if unit == time.Hour && (n > 2562047 || n < -2562047) {
				return Duration{}, ErrLimit
			}
			delta = time.Duration(n) * unit
		}
		if delta > 0 && d.Clock+delta < d.Clock || delta < 0 && d.Clock+delta > d.Clock {
			return Duration{}, ErrLimit
		}
		d.Clock += delta
		s = s[len(v[0]):]
	}
}

// PointFromFormat parses a Go layout in the supplied location.
func PointFromFormat(layout, s string, z *time.Location) (DatePoint, error) {
	if len(layout) > 256 || len(s) > 4096 || z == nil {
		return DatePoint{}, ErrFormat
	}
	t, err := time.ParseInLocation(layout, s, z)
	return Point(t), err
}

// ParseBounds splits ISO 80000 or Bourbaki endpoints and flags.
func ParseBounds(s string, bourbaki bool) (string, string, Bounds, error) {
	if len(s) < 3 || len(s) > 4096 {
		return "", "", 0, ErrFormat
	}
	l, r, forbidden := byte('('), byte(')'), "[]()"
	if bourbaki {
		l, r, forbidden = ']', '[', "[]"
	}
	start, end := s[0], s[len(s)-1]
	a, b, ok := strings.Cut(s[1:len(s)-1], ",")
	if !ok || start != '[' && start != l || end != ']' && end != r || strings.ContainsAny(a+b, forbidden+",") {
		return "", "", 0, ErrFormat
	}
	return strings.TrimSpace(a), strings.TrimSpace(b), bounds(start == '[', end == ']'), nil
}

// Build wraps two formatted endpoints with the selected brackets.
func (b Bounds) Build(a, e string, bourbaki bool) string {
	l, r := "(", ")"
	if bourbaki {
		l, r = "]", "["
	}
	if b.IsStartIncluded() {
		l = "["
	}
	if b.IsEndIncluded() {
		r = "]"
	}
	return l + a + ", " + e + r
}

// ToBourbaki implements Period::toBourbaki.
func (p Period) ToBourbaki(layout string) string {
	return p.b.Build(p.start.Format(layout), p.end.Format(layout), true)
}

// ToISO80000 implements Period::toIso80000.
func (p Period) ToISO80000(layout string) string {
	return p.b.Build(p.start.Format(layout), p.end.Format(layout), false)
}

// FromBourbaki implements Period::fromBourbaki.
func FromBourbaki(layout, s string, z *time.Location) (Period, error) {
	return notation(layout, s, z, true)
}

// FromISO80000 implements Period::fromIso80000.
func FromISO80000(layout, s string, z *time.Location) (Period, error) {
	return notation(layout, s, z, false)
}
func notation(layout, s string, z *time.Location, bourbaki bool) (Period, error) {
	a, e, b, err := ParseBounds(s, bourbaki)
	if err != nil {
		return Period{}, err
	}
	return parsed(layout, a, e, z, b)
}
func parsed(layout, a, e string, z *time.Location, b Bounds) (Period, error) {
	start, err := PointFromFormat(layout, a, z)
	if err != nil {
		return Period{}, err
	}
	end, err := PointFromFormat(layout, e, z)
	if err != nil {
		return Period{}, err
	}
	return FromDate(start.Time, end.Time, b)
}

// FromISO8601 implements Period::fromIso8601.
func FromISO8601(layout, s string, z *time.Location, b Bounds) (Period, error) {
	if len(s) > 4096 {
		return Period{}, ErrLimit
	}
	a, e, ok := strings.Cut(s, "/")
	if !ok {
		return Period{}, ErrFormat
	}
	a = strings.TrimSpace(a)
	e = strings.TrimSpace(e)
	if strings.HasPrefix(a, "P") || strings.HasPrefix(e, "P") {
		before := strings.HasPrefix(a, "P")
		if before {
			a, e = e, a
		}
		d, err := DurationFromISO(e)
		if err != nil {
			return Period{}, err
		}
		t, err := PointFromFormat(layout, a, z)
		if err != nil {
			return Period{}, err
		}
		if before {
			return Before(t.Time, d, b)
		}
		return After(t.Time, d, b)
	}
	left, right := digits.FindAllStringIndex(a, -1), digits.FindAllStringIndex(e, -1)
	if len(right) == 0 || len(right) > len(left) {
		return Period{}, ErrFormat
	}
	if len(right) < len(left) {
		e = a[:left[len(left)-len(right)][0]] + e
	}
	return parsed(layout, a, e, z, b)
}

// PointFromDateString parses an RFC 3339 instant, a local timestamp or a date.
func PointFromDateString(s string, z *time.Location) (DatePoint, error) {
	for _, layout := range []string{time.RFC3339Nano, time.DateTime, time.DateOnly} {
		if p, err := PointFromFormat(layout, s, z); err == nil {
			return p, nil
		}
	}
	return DatePoint{}, ErrFormat
}
