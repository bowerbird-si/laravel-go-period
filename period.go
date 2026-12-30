package period

import (
	"encoding/json"
	"errors"
	"time"
)

// Bounds follows the declaration order of League's Bounds enum.
type Bounds uint8

const (
	IncludeStartExcludeEnd Bounds = iota
	IncludeAll
	ExcludeStartIncludeEnd
	ExcludeAll
)

// IsStartIncluded implements Bounds::isStartIncluded.
func (b Bounds) IsStartIncluded() bool { return b < 2 }

// IsEndIncluded implements Bounds::isEndIncluded.
func (b Bounds) IsEndIncluded() bool { return b == 1 || b == 2 }
func bounds(s, e bool) Bounds {
	if s {
		if e {
			return IncludeAll
		}
		return IncludeStartExcludeEnd
	}
	if e {
		return ExcludeStartIncludeEnd
	}
	return ExcludeAll
}

// IncludeStart implements Bounds::includeStart.
func (b Bounds) IncludeStart() Bounds { return bounds(true, b.IsEndIncluded()) }

// IncludeEnd implements Bounds::includeEnd.
func (b Bounds) IncludeEnd() Bounds { return bounds(b.IsStartIncluded(), true) }

// ExcludeStart implements Bounds::excludeStart.
func (b Bounds) ExcludeStart() Bounds { return bounds(false, b.IsEndIncluded()) }

// ExcludeEnd implements Bounds::excludeEnd.
func (b Bounds) ExcludeEnd() Bounds { return bounds(b.IsStartIncluded(), false) }

// EqualsStart implements Bounds::equalsStart.
func (b Bounds) EqualsStart(c Bounds) bool { return b.IsStartIncluded() == c.IsStartIncluded() }

// EqualsEnd implements Bounds::equalsEnd.
func (b Bounds) EqualsEnd(c Bounds) bool { return b.IsEndIncluded() == c.IsEndIncluded() }

// ReplaceStart implements Bounds::replaceStart.
func (b Bounds) ReplaceStart(c Bounds) Bounds { return bounds(c.IsStartIncluded(), b.IsEndIncluded()) }

// ReplaceEnd implements Bounds::replaceEnd.
func (b Bounds) ReplaceEnd(c Bounds) Bounds { return bounds(b.IsStartIncluded(), c.IsEndIncluded()) }

var (
	ErrInterval = errors.New("use ordered endpoints and valid bounds")
	ErrOverlap  = errors.New("intervals must overlap")
	ErrGap      = errors.New("intervals must be disjoint")
	ErrStep     = errors.New("choose a step that advances the range")
	ErrLimit    = errors.New("interval operation exceeds limits")
	ErrFormat   = errors.New("invalid interval format")
)

// Period holds two instants at PHP microsecond precision.
type Period struct {
	start, end time.Time
	b          Bounds
}

// StartDate implements Period::startDate.
func (p Period) StartDate() time.Time { return p.start }

// EndDate implements Period::endDate.
func (p Period) EndDate() time.Time { return p.end }

// Bounds implements Period::bounds.
func (p Period) Bounds() Bounds { return p.b }

// FromDate implements Period::fromDate. Validate endpoint order and truncate both instants to microseconds.
func FromDate(s, e time.Time, b Bounds) (Period, error) {
	s = s.Truncate(time.Microsecond)
	e = e.Truncate(time.Microsecond)
	if s.After(e) || b > 3 || s.UTC().Year() < 1 || e.UTC().Year() > 9999 {
		return Period{}, ErrInterval
	}
	return Period{s, e, b}, nil
}

// FromTimestamp implements Period::fromTimestamp. Build a UTC interval from Unix seconds.
func FromTimestamp(s, e int64, b Bounds) (Period, error) {
	return FromDate(time.Unix(s, 0).UTC(), time.Unix(e, 0).UTC(), b)
}

// StartingOn implements Period::startingOn.
func (p Period) StartingOn(t time.Time) (Period, error) { return FromDate(t, p.end, p.b) }

// EndingOn implements Period::endingOn.
func (p Period) EndingOn(t time.Time) (Period, error) { return FromDate(p.start, t, p.b) }

// BoundedBy implements Period::boundedBy.
func (p Period) BoundedBy(b Bounds) (Period, error) { return FromDate(p.start, p.end, b) }

// TimeDuration implements Period::timeDuration. Subtract whole Unix timestamps, ignoring fractional seconds.
func (p Period) TimeDuration() int64 { return p.end.Unix() - p.start.Unix() }

// TimeDurationDiff implements Period::timeDurationDiff. Subtract the other interval’s elapsed seconds.
func (p Period) TimeDurationDiff(q Period) int64 { return p.TimeDuration() - q.TimeDuration() }

const iso = "2006-01-02T15:04:05.000000Z"

// ToISO8601 implements Period::toIso8601.
func (p Period) ToISO8601() string { return p.start.UTC().Format(iso) + "/" + p.end.UTC().Format(iso) }

// MarshalJSON serializes UTC endpoints and both inclusion flags.
func (p Period) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"startDate": p.start.UTC().Format(iso), "endDate": p.end.UTC().Format(iso), "startDateIncluded": p.b.IsStartIncluded(), "endDateIncluded": p.b.IsEndIncluded()})
}

// Equals implements Period::equals.
func (p Period) Equals(q Period) bool {
	return p.start.Equal(q.start) && p.end.Equal(q.end) && p.b == q.b
}

// IsStartedBy implements Period::isStartedBy.
func (p Period) IsStartedBy(q Period) bool { return p.start.Equal(q.start) && p.b.EqualsStart(q.b) }

// IsEndedBy implements Period::isEndedBy.
func (p Period) IsEndedBy(q Period) bool { return p.end.Equal(q.end) && p.b.EqualsEnd(q.b) }

// MeetsOnStart implements Period::meetsOnStart.
func (p Period) MeetsOnStart(q Period) bool {
	return p.end.Equal(q.start) && p.b.IsEndIncluded() && q.b.IsStartIncluded()
}

// MeetsOnEnd implements Period::meetsOnEnd.
func (p Period) MeetsOnEnd(q Period) bool { return q.MeetsOnStart(p) }

// BordersOnStart implements Period::bordersOnStart.
func (p Period) BordersOnStart(q Period) bool { return p.end.Equal(q.start) && !p.MeetsOnStart(q) }

// BordersOnEnd implements Period::bordersOnEnd.
func (p Period) BordersOnEnd(q Period) bool { return q.BordersOnStart(p) }

// Abuts implements Period::abuts. Test whether two endpoints touch without sharing an included instant.
func (p Period) Abuts(q Period) bool { return p.BordersOnStart(q) || q.BordersOnStart(p) }

// Meets implements Period::meets. Test whether the touching endpoints are both included.
func (p Period) Meets(q Period) bool { return p.MeetsOnStart(q) || q.MeetsOnStart(p) }

// IsBefore implements Period::isBefore.
func (p Period) IsBefore(q Period) bool { return p.end.Before(q.start) || p.BordersOnStart(q) }

// IsAfter implements Period::isAfter.
func (p Period) IsAfter(q Period) bool { return q.IsBefore(p) }

// Overlaps implements Period::overlaps. Test for shared time, including a shared closed endpoint.
func (p Period) Overlaps(q Period) bool {
	return p.Meets(q) || (!p.Abuts(q) && p.start.Before(q.end) && p.end.After(q.start))
}

// ContainsPoint implements Period::containsPoint. Check a single instant against both endpoint flags.
func (p Period) ContainsPoint(t time.Time) bool { return !Point(t).IsBefore(p) && !Point(t).IsAfter(p) }

// Contains implements Period::contains. Check containment with the endpoint rules of league/period 5.4.
func (p Period) Contains(q Period) bool {
	switch {
	case p.start.Equal(q.start) && p.end.Equal(q.end):
		return p.b == q.b || p.b == IncludeAll
	case p.start.Equal(q.start):
		return (p.IsStartedBy(q) || p.b.IsStartIncluded()) && p.ContainsPoint(q.end)
	case p.end.Equal(q.end):
		return (p.IsEndedBy(q) || p.b.IsEndIncluded()) && p.ContainsPoint(q.start)
	default:
		return p.start.Before(q.start) && p.end.After(q.end)
	}
}

// IsDuring implements Period::isDuring.
func (p Period) IsDuring(q Period) bool { return q.Contains(p) }

// Merge implements Period::merge. Enclose the intervals, including any gap between them.
func (p Period) Merge(others ...Period) Period {
	for _, q := range others {
		if q.start.Before(p.start) {
			p.start = q.start
			p.b = p.b.ReplaceStart(q.b)
		}
		if q.end.After(p.end) {
			p.end = q.end
			p.b = p.b.ReplaceEnd(q.b)
		}
	}
	return p
}

// Intersect implements Period::intersect. Return the shared interval or an error for disjoint inputs.
func (p Period) Intersect(others ...Period) (Period, error) {
	for _, q := range others {
		if !p.Overlaps(q) {
			return Period{}, ErrOverlap
		}
		if q.start.After(p.start) {
			p.start = q.start
			p.b = p.b.ReplaceStart(q.b)
		}
		if q.end.Before(p.end) {
			p.end = q.end
			p.b = p.b.ReplaceEnd(q.b)
		}
	}
	return p, nil
}

// Gap implements Period::gap. Return the interval between disjoint inputs.
func (p Period) Gap(q Period) (Period, error) {
	if p.Overlaps(q) {
		return Period{}, ErrGap
	}
	if q.start.After(p.start) {
		return FromDate(p.end, q.start, bounds(!p.b.IsEndIncluded(), !q.b.IsStartIncluded()))
	}
	return FromDate(q.end, p.start, p.b)
}

// Diff implements Period::diff. Return the parts outside the intersection of overlapping intervals.
func (p Period) Diff(q Period) (Sequence, error) {
	if p.Equals(q) {
		return Sequence{}, nil
	}
	i, err := p.Intersect(q)
	if err != nil {
		return nil, err
	}
	m := p.Merge(q)
	left := Period{m.start, i.start, bounds(m.b.IsStartIncluded(), !i.b.IsStartIncluded())}
	right := Period{i.end, m.end, bounds(!i.b.IsEndIncluded(), m.b.IsEndIncluded())}
	if m.start.Equal(i.start) {
		return Sequence{right}, nil
	}
	if m.end.Equal(i.end) {
		return Sequence{left}, nil
	}
	return Sequence{left, right}, nil
}

// Union implements Period::union. Combine overlapping periods and retain separate disjoint ones.
func (p Period) Union(q ...Period) Sequence { return append(Sequence{p}, q...).Unions() }

// Subtract implements Period::subtract. Remove each supplied interval in order, preserving the remaining pieces.
func (p Period) Subtract(q ...Period) (Sequence, error) { return Sequence{p}.Subtract(q) }

// Version is the module version.
const Version = "0.1.0"
