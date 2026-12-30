package period

import (
	"iter"
	"time"
)

// DatePoint retains the location used to calculate calendar boundaries.
type DatePoint struct{ time.Time }

// Point retains a local time at microsecond precision.
func Point(t time.Time) DatePoint { return DatePoint{t.Truncate(time.Microsecond)} }

// PointFromTimestamp builds a UTC date point from Unix seconds.
func PointFromTimestamp(n int64) DatePoint { return Point(time.Unix(n, 0).UTC()) }

// IsBefore implements DatePoint::isBefore.
func (d DatePoint) IsBefore(p Period) bool { return d.Before(p.start) || d.BordersOnStart(p) }

// IsAfter implements DatePoint::isAfter.
func (d DatePoint) IsAfter(p Period) bool { return d.After(p.end) || d.BordersOnEnd(p) }

// BordersOnStart implements DatePoint::bordersOnStart.
func (d DatePoint) BordersOnStart(p Period) bool { return d.Equal(p.start) && !p.b.IsStartIncluded() }

// BordersOnEnd implements DatePoint::bordersOnEnd.
func (d DatePoint) BordersOnEnd(p Period) bool { return d.Equal(p.end) && !p.b.IsEndIncluded() }

// IsStarting implements DatePoint::isStarting.
func (d DatePoint) IsStarting(p Period) bool { return d.Equal(p.start) && p.b.IsStartIncluded() }

// IsEnding implements DatePoint::isEnding.
func (d DatePoint) IsEnding(p Period) bool { return d.Equal(p.end) && p.b.IsEndIncluded() }

// IsDuring implements DatePoint::isDuring.
func (d DatePoint) IsDuring(p Period) bool { return p.ContainsPoint(d.Time) }

// Abuts implements DatePoint::abuts. Test whether two endpoints touch without sharing an included instant.
func (d DatePoint) Abuts(p Period) bool { return d.BordersOnStart(p) || d.BordersOnEnd(p) }

// Duration applies calendar components before elapsed clock time.
type Duration struct {
	Years, Months, Days int
	Clock               time.Duration
}

// FromSeconds implements Duration::fromSeconds. Combine signed seconds and a positive microsecond fraction.
func FromSeconds(s int64, us int) (Duration, error) {
	if us < 0 || us > 999999 || s > 9223372035 || s < -9223372035 {
		return Duration{}, ErrLimit
	}
	if s < 0 {
		us = -us
	}
	return Duration{Clock: time.Duration(s)*time.Second + time.Duration(us)*time.Microsecond}, nil
}
func (d Duration) apply(t time.Time, k int) (time.Time, error) {
	if d.Years < -10000 || d.Years > 10000 || d.Months < -120000 || d.Months > 120000 || d.Days < -3660000 || d.Days > 3660000 {
		return t, ErrLimit
	}
	// Rebuilding an unchanged local time would lose the second pass of a repeated hour.
	if k != 0 && (d.Years != 0 || d.Months != 0 || d.Days != 0) {
		wall := time.Date(t.Year()+k*d.Years, t.Month()+time.Month(k*d.Months), t.Day()+k*d.Days, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
		t = resolve(wall, t.Location())
	}
	t = t.Add(time.Duration(k) * d.Clock.Truncate(time.Microsecond))
	if t.UTC().Year() < 1 || t.UTC().Year() > 9999 {
		return t, ErrLimit
	}
	return t, nil
}

// resolve advances nonexistent local times by the size of the DST gap.
func resolve(w time.Time, z *time.Location) time.Time {
	t := time.Date(w.Year(), w.Month(), w.Day(), w.Hour(), w.Minute(), w.Second(), w.Nanosecond(), z)
	_, offset := t.Zone()
	// Prefer the earlier instant in a repeated hour.
	_, previous := t.Add(-24 * time.Hour).Zone()
	if previous > offset {
		earlier := t.Add(time.Duration(offset-previous) * time.Second)
		_, actual := earlier.Zone()
		if actual == previous {
			return earlier
		}
	}
	if delta := w.Unix() - t.Unix() - int64(offset); delta > 0 {
		t = t.Add(time.Duration(delta) * time.Second)
	}
	return t
}

// AddTo applies the calendar fields before the clock fields.
func (d Duration) AddTo(t time.Time) (time.Time, error) { return d.apply(t, 1) }

// AdjustedTo implements Duration::adjustedTo. Normalize the interval relative to one date.
func (d Duration) AdjustedTo(t time.Time) (Duration, error) {
	e, err := d.AddTo(t)
	if err != nil {
		return Duration{}, err
	}
	return between(t, e), nil
}
func between(t, e time.Time) Duration {
	e = e.In(t.Location())
	k := 1
	if e.Before(t) {
		k = -1
	}
	m := (e.Year()-t.Year())*12 + int(e.Month()-t.Month())
	at := func(months, days int) time.Time {
		v, _ := Duration{Months: months, Days: days}.apply(t, 1)
		return v
	}
	overshoots := func(v time.Time) bool { return v.Compare(e) == k }
	for m != 0 && overshoots(at(m, 0)) {
		m -= k
	}
	civil := func(v time.Time) int64 {
		y, month, day := v.Date()
		return time.Date(y, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400
	}
	days := int(civil(e) - civil(at(m, 0)))
	for days*k > 0 && overshoots(at(m, days)) {
		days -= k
	}
	return Duration{m / 12, m % 12, days, e.Sub(at(m, days))}
}

// DateInterval implements Period::dateInterval. Resolve calendar months and days before the remaining elapsed time.
func (p Period) DateInterval() Duration { return between(p.start, p.end) }

// DateIntervalDiff implements Period::dateIntervalDiff. Compare calendar durations using the receiver’s start date.
func (p Period) DateIntervalDiff(q Period) (Duration, error) {
	e, err := q.DateInterval().AddTo(p.start)
	if err != nil {
		return Duration{}, err
	}
	return between(p.end, e), nil
}

// DurationCompare implements Period::durationCompare. Compare durations at this start, preserving calendar units.
func (p Period) DurationCompare(d Duration) (int, error) {
	e, err := d.AddTo(p.start)
	// PHP adds a DateTime::diff interval in local wall time.
	actual := p.end
	if p.TimeDuration() < 86400 && p.start.Location() == p.end.Location() {
		_, a := p.start.Zone()
		_, b := p.end.Zone()
		if a > b {
			actual = actual.Add(time.Duration(a-b) * time.Second)
		}
	}
	return actual.Compare(e), err
}

// After implements Period::after. Add a duration to a fixed start.
func After(s time.Time, d Duration, b Bounds) (Period, error) {
	return (Period{s, s, b}).MoveEndDate(d)
}

// Before implements Period::before. Subtract a duration from a fixed end.
func Before(e time.Time, d Duration, b Bounds) (Period, error) {
	return (Period{e, e, b}).WithDurationBeforeEnd(d)
}

// Around implements Period::around. Move both ways from the same midpoint.
func Around(t time.Time, d Duration, b Bounds) (Period, error) { return (Period{t, t, b}).Expand(d) }

// WithDurationBeforeEnd implements Period::withDurationBeforeEnd.
func (p Period) WithDurationBeforeEnd(d Duration) (Period, error) {
	s, err := d.apply(p.end, -1)
	if err != nil {
		return Period{}, err
	}
	return p.StartingOn(s)
}

// WithDurationAfterStart implements Period::withDurationAfterStart.
func (p Period) WithDurationAfterStart(d Duration) (Period, error) { return After(p.start, d, p.b) }
func (p Period) shift(d Duration, a, b int) (Period, error) {
	s, err := d.apply(p.start, a)
	if err != nil {
		return Period{}, err
	}
	e, err := d.apply(p.end, b)
	if err != nil {
		return Period{}, err
	}
	return FromDate(s, e, p.b)
}

// MoveStartDate implements Period::moveStartDate.
func (p Period) MoveStartDate(d Duration) (Period, error) { return p.shift(d, 1, 0) }

// MoveEndDate implements Period::moveEndDate.
func (p Period) MoveEndDate(d Duration) (Period, error) { return p.shift(d, 0, 1) }

// Move implements Period::move. Shift both endpoints independently.
func (p Period) Move(d Duration) (Period, error) { return p.shift(d, 1, 1) }

// Expand implements Period::expand. Subtract the duration from the start and add it to the end.
func (p Period) Expand(d Duration) (Period, error) { return p.shift(d, -1, 1) }

// Unit selects a calendar boundary.
type Unit uint8

const (
	Second Unit = iota
	Minute
	Hour
	Day
	ISOWeek
	Month
	Quarter
	Semester
	Year
	ISOYear
)

func isoMonday(y, w int, z *time.Location) time.Time {
	t := time.Date(y, 1, 4, 0, 0, 0, 0, time.UTC)
	return resolve(t.AddDate(0, 0, (w-1)*7-(int(t.Weekday())+6)%7), z)
}

// FromISOWeek implements Period::fromIsoWeek.
func FromISOWeek(y, w int, z *time.Location, b Bounds) (Period, error) {
	if z == nil || y < 1 || y > 9999 || w < -530000 || w > 530000 {
		return Period{}, ErrLimit
	}
	return After(isoMonday(y, w, z), Duration{Days: 7}, b)
}

// FromISOYear implements Period::fromIsoYear.
func FromISOYear(y int, z *time.Location, b Bounds) (Period, error) {
	if z == nil || y < 1 || y > 9999 {
		return Period{}, ErrLimit
	}
	return FromDate(isoMonday(y, 1, z), isoMonday(y+1, 1, z), b)
}
func calendar(y, m, day int, z *time.Location, b Bounds, d Duration) (Period, error) {
	if z == nil || y < 1 || y > 9999 || m < -120000 || m > 120000 || day < -3660000 || day > 3660000 {
		return Period{}, ErrLimit
	}
	wall := time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC)
	if d.Months != 0 || d.Years != 0 {
		return FromDate(resolve(wall, z), resolve(wall.AddDate(d.Years, d.Months, 0), z), b)
	}
	return After(resolve(wall, z), d, b)
}

// FromDay implements Period::fromDay.
func FromDay(y, m, d int, z *time.Location, b Bounds) (Period, error) {
	return calendar(y, m, d, z, b, Duration{Days: 1})
}

// FromMonth implements Period::fromMonth.
func FromMonth(y, m int, z *time.Location, b Bounds) (Period, error) {
	return calendar(y, m, 1, z, b, Duration{Months: 1})
}

// FromQuarter implements Period::fromQuarter.
func FromQuarter(y, q int, z *time.Location, b Bounds) (Period, error) {
	if q < -40000 || q > 40000 {
		return Period{}, ErrLimit
	}
	return calendar(y, 3*q-2, 1, z, b, Duration{Months: 3})
}

// FromSemester implements Period::fromSemester.
func FromSemester(y, s int, z *time.Location, b Bounds) (Period, error) {
	if s < -20000 || s > 20000 {
		return Period{}, ErrLimit
	}
	return calendar(y, 6*s-5, 1, z, b, Duration{Months: 6})
}

// FromYear implements Period::fromYear.
func FromYear(y int, z *time.Location, b Bounds) (Period, error) {
	return calendar(y, 1, 1, z, b, Duration{Years: 1})
}

// Unit selects a calendar boundary.
func (d DatePoint) Unit(u Unit, b Bounds) (Period, error) {
	t := d.Time
	y, m, day := t.Date()
	z := t.Location()
	iy, w := t.ISOWeek()
	switch u {
	case Second, Minute, Hour:
		step := []time.Duration{time.Second, time.Minute, time.Hour}[u]
		sub := time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second + time.Duration(t.Nanosecond())
		return After(t.Add(-(sub % step)), Duration{Clock: step}, b)
	case Day:
		return FromDay(y, int(m), day, z, b)
	case ISOWeek:
		return FromISOWeek(iy, w, z, b)
	case Month:
		return FromMonth(y, int(m), z, b)
	case Quarter:
		return FromQuarter(y, (int(m)-1)/3+1, z, b)
	case Semester:
		return FromSemester(y, (int(m)-1)/6+1, z, b)
	case Year:
		return FromYear(y, z, b)
	case ISOYear:
		return FromISOYear(iy, z, b)
	}
	return Period{}, ErrInterval
}

// SnapTo implements Period::snapTo. Round endpoints outward to calendar boundaries in their own zones.
func (p Period) SnapTo(u Unit) (Period, error) {
	a, err := Point(p.start).Unit(u, p.b)
	if err != nil {
		return Period{}, err
	}
	b, err := Point(p.end).Unit(u, p.b)
	if err != nil {
		return Period{}, err
	}
	e := b.end
	if b.start.Equal(p.end) {
		e = p.end
	}
	return FromDate(a.start, e, p.b)
}

// RangeForward implements Period::rangeForward. Yield dates lazily from the start, honoring both endpoint flags.
func (p Period) RangeForward(d Duration) iter.Seq2[time.Time, error] { return p.walk(d, 1) }

// RangeBackwards implements Period::rangeBackwards. Yield dates lazily from the end, honoring both endpoint flags.
func (p Period) RangeBackwards(d Duration) iter.Seq2[time.Time, error] { return p.walk(d, -1) }
func (p Period) walk(d Duration, k int) iter.Seq2[time.Time, error] {
	return func(yield func(time.Time, error) bool) {
		t, last, first, include := p.start, p.end, p.b.IsStartIncluded(), p.b.IsEndIncluded()
		if k < 0 {
			t, last, first, include = p.end, p.start, include, first
		}
		for t.Compare(last)*k < 0 || include && t.Equal(last) {
			if first && !yield(t, nil) {
				return
			}
			if t.Equal(last) {
				return
			}
			next, err := d.apply(t, k)
			if err == nil && next.Compare(t) != k {
				err = ErrStep
			}
			if err != nil {
				yield(time.Time{}, err)
				return
			}
			t = next
			first = true
		}
	}
}

// SplitForward implements Period::splitForward. Start each piece at a forward range point and clip the last piece.
func (p Period) SplitForward(d Duration) iter.Seq2[Period, error] {
	return func(yield func(Period, error) bool) {
		for s, err := range p.RangeForward(d) {
			if err != nil {
				yield(Period{}, err)
				return
			}
			e, err := d.AddTo(s)
			if err == nil && !e.After(s) {
				err = ErrStep
			}
			if err != nil {
				yield(Period{}, err)
				return
			}
			if e.After(p.end) {
				e = p.end
			}
			if !yield(Period{s, e, p.b}, nil) {
				return
			}
		}
	}
}

// SplitBackwards implements Period::splitBackwards. Work back from the end and clip the first piece.
func (p Period) SplitBackwards(d Duration) iter.Seq2[Period, error] {
	return func(yield func(Period, error) bool) {
		for e := p.end; ; {
			s, err := d.apply(e, -1)
			if err == nil && !s.Before(e) {
				err = ErrStep
			}
			if err != nil {
				yield(Period{}, err)
				return
			}
			if s.Before(p.start) {
				s = p.start
			}
			if !yield(Period{s, e, p.b}, nil) || s.Equal(p.start) {
				return
			}
			e = s
		}
	}
}

// DateRange holds the finite endpoints and inclusion flags of PHP's DatePeriod.
type DateRange struct {
	Start        time.Time
	End          time.Time
	IncludeStart bool
	IncludeEnd   bool
}

// FromRange keeps both endpoint flags, for example those of a closed range.
func FromRange(r DateRange) (Period, error) {
	return FromDate(r.Start, r.End, bounds(r.IncludeStart, r.IncludeEnd))
}

// FromDateRange overrides a range's bounds as Period::fromDateRange does.
func FromDateRange(r DateRange, b Bounds) (Period, error) { return FromDate(r.Start, r.End, b) }

// DateRangeForward reproduces Period::dateRangeForward, excluding the end.
func (p Period) DateRangeForward(d Duration, includeStart bool) iter.Seq2[time.Time, error] {
	p.b = bounds(includeStart, false)
	return p.RangeForward(d)
}

// DateRangeBackwards reproduces Period::dateRangeBackwards, excluding the start.
func (p Period) DateRangeBackwards(d Duration, includeEnd bool) iter.Seq2[time.Time, error] {
	p.b = bounds(false, includeEnd)
	return p.RangeBackwards(d)
}
