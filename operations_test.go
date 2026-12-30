package period

import (
	"bytes"
	"errors"
	"iter"
	"reflect"
	"testing"
	"time"
)

func TestOperations(t *testing.T) {
	b := IncludeStartExcludeEnd
	must := func(p Period, e error) Period {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	p := must(FromISO8601(time.DateOnly, "2024-01-31/P1M", time.UTC, b))
	if p.ToISO80000(time.DateOnly) != "[2024-01-31, 2024-03-02)" || !p.Equals(must(FromBourbaki(time.DateOnly, "[2024-01-31, 2024-03-02[", time.UTC))) || !p.Equals(must(FromISO80000(time.DateOnly, p.ToISO80000(time.DateOnly), time.UTC))) {
		t.Fatal(p)
	}
	if must(FromISO8601(time.DateOnly, "2024-02-28/29", time.UTC, b)).TimeDuration() != 86400 {
		t.Fatal("short end")
	}
	if _, err := FromTimestamp(5, 2, b); !errors.Is(err, ErrInterval) {
		t.Fatal(err)
	}
	for _, test := range []struct {
		parse func(string) (Duration, error)
		text  string
		want  Duration
	}{
		{DurationFromChrono, "1:02.03", Duration{Clock: 62030000 * time.Microsecond}},
		{DurationFromTime, "-1:02", Duration{Clock: -62 * time.Minute}},
		{DurationFromISO, "PT5M23658F", Duration{Clock: 5*time.Minute + 23658*time.Microsecond}},
		{DurationFromISO, "P0000-00-00T00:05:00.023658", Duration{Clock: 5*time.Minute + 23658*time.Microsecond}},
		{DurationFromDateString, "-1 day +2 hours", Duration{Days: -1, Clock: 2 * time.Hour}},
	} {
		got, e := test.parse(test.text)
		if e != nil || got != test.want {
			t.Fatal(test.text, got, e)
		}
	}
	a := must(FromTimestamp(0, 20, b))
	c := must(FromTimestamp(10, 30, b))
	s := Sequence{a, c}
	if !must(s.Get(-1)).Equals(c) {
		t.Fatal(s)
	}
	if _, err := s.Get(-3); !errors.Is(err, ErrIndex) {
		t.Fatal(err)
	}
	inter, err := s.Intersections()
	if err != nil || !inter.Contains(must(a.Intersect(c))) {
		t.Fatal(inter, err)
	}
	if !s.Unions().Contains(a.Merge(c)) {
		t.Fatal(s)
	}
	if gaps, err := s.Gaps(); err != nil || len(gaps) > 0 {
		t.Fatal(gaps, err)
	}
	if !must(s.Remove(0)).Equals(a) || s.Insert(0, a) != nil || s.Set(-1, c) != nil || s.TotalTimeDuration() != 40 {
		t.Fatal(s)
	}
	if _, err := a.Gap(c); !errors.Is(err, ErrGap) {
		t.Fatal(err)
	}
	if _, err := a.Intersect(p); !errors.Is(err, ErrOverlap) {
		t.Fatal(err)
	}
	d := Duration{Clock: 7 * time.Second}
	count := 0
	for _, err := range a.RangeBackwards(d) {
		if err != nil {
			t.Fatal(err)
		}
		count++
	}
	if count != 2 {
		t.Fatal(count)
	}
	for _, split := range []func(Duration) iter.Seq2[Period, error]{a.SplitForward, a.SplitBackwards} {
		count = 0
		for _, err := range split(d) {
			if err != nil {
				t.Fatal(err)
			}
			count++
		}
		if count != 3 {
			t.Fatal(count)
		}
	}
	count = 0
	for _, err := range a.RangeForward(Duration{}) {
		if err != nil && !errors.Is(err, ErrStep) {
			t.Fatal(err)
		}
		count++
		if count > 2 {
			t.Fatal("step")
		}
	}
	if count != 2 {
		t.Fatal(count)
	}
	huge := must(FromTimestamp(0, 31556952000, b))
	count = 0
	for _, err := range huge.RangeForward(Duration{Clock: time.Microsecond}) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if count == 4 {
			break
		}
	}
	if count != 4 {
		t.Fatal(count)
	}
	z, err := time.LoadLocation("Europe/Brussels")
	if err != nil {
		t.Fatal(err)
	}
	day := must(FromDay(2024, 3, 31, z, b))
	if day.TimeDuration() != 82800 || day.DateInterval().Days != 1 {
		t.Fatal(day)
	}
	if must(a.Move(d)).StartDate().Unix() != 7 {
		t.Fatal(a)
	}
}
func TestChart(t *testing.T) {
	style := Labels{Roman: true, Prefix: "(", Suffix: ")"}
	if got, err := style.Format("xiv"); err != nil || got != "(XIV)" {
		t.Fatal(got, err)
	}
	if got, err := style.Generate(2); err != nil || !reflect.DeepEqual(got, []string{"()", "(I)"}) {
		t.Fatal(got, err)
	}
	if _, err := (Labels{Prefix: "\n"}).Format("A"); err == nil {
		t.Fatal("invalid affix")
	}
	a, err := FromTimestamp(0, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	l := Labels{Latin: "Z"}
	if got, err := l.Generate(2); err != nil || !reflect.DeepEqual(got, []string{"Z", "AA"}) {
		t.Fatal(got, err)
	}
	roman := Labels{Start: 4, Roman: true, Reverse: true, Lower: true, Prefix: "(", Suffix: ")"}
	if got, err := roman.Generate(2); err != nil || !reflect.DeepEqual(got, []string{"(v)", "(iv)"}) {
		t.Fatal(got, err)
	}
	data, err := DatasetFromItems([]Sequence{{a}}, l)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	c := DefaultChart()
	c.Width = 10
	if err := c.Stroke(&out, data); err != nil || out.String() != " Z [--------)\n" {
		t.Fatal(out.String(), err)
	}
	if _, err := (Labels{Latin: "!"}).Generate(1); err == nil {
		t.Fatal("invalid label")
	}
}

func TestBoundaries(t *testing.T) {
	for b := IncludeStartExcludeEnd; b <= ExcludeAll; b++ {
		if !b.IncludeStart().IsStartIncluded() || !b.IncludeEnd().IsEndIncluded() || b.ExcludeStart().IsStartIncluded() || b.ExcludeEnd().IsEndIncluded() {
			t.Fatal(b)
		}
		for c := IncludeStartExcludeEnd; c <= ExcludeAll; c++ {
			if !b.ReplaceStart(c).EqualsStart(c) || !b.ReplaceEnd(c).EqualsEnd(c) {
				t.Fatal(b, c)
			}
		}
	}
	a, err := FromTimestamp(0, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	c, err := FromRange(DateRange{a.end, a.end.Add(time.Hour), true, true})
	if err != nil {
		t.Fatal(err)
	}
	if !c.IsAfter(a) || !a.BordersOnStart(c) || !c.BordersOnEnd(a) || !c.IsStartedBy(c) || !c.IsEndedBy(c) {
		t.Fatal(a, c)
	}
	pt := PointFromTimestamp(20)
	if !pt.Abuts(a) || !pt.BordersOnEnd(a) || !pt.IsAfter(a) || !pt.IsStarting(c) || !pt.IsDuring(c) || !Point(c.end).IsEnding(c) || !Point(a.start).IsBefore(c) {
		t.Fatal(pt)
	}
	closed, err := a.BoundedBy(IncludeAll)
	if err != nil || !closed.MeetsOnStart(c) || !c.MeetsOnEnd(closed) {
		t.Fatal(closed, err)
	}
	d := Duration{Clock: 10 * time.Second}
	before, err := Before(a.end, d, 0)
	if err != nil {
		t.Fatal(err)
	}
	around, err := Around(before.start, d, 0)
	if err != nil || !around.Equals(a) {
		t.Fatal(around, err)
	}
	moved, err := a.MoveStartDate(d)
	if err != nil || !moved.Equals(before) {
		t.Fatal(moved, err)
	}
	short, err := a.WithDurationAfterStart(d)
	if err != nil || !short.Abuts(before) {
		t.Fatal(short, err)
	}
	if diff, err := a.DateIntervalDiff(short); err != nil || diff.Clock != -10*time.Second {
		t.Fatal(diff, err)
	}
	if got, err := d.AdjustedTo(a.start); err != nil || got != d {
		t.Fatal(got, err)
	}
	for u := Second; u <= ISOYear; u++ {
		if _, err := a.SnapTo(u); err != nil {
			t.Fatal(u, err)
		}
		if _, err := pt.Unit(u, 0); err != nil {
			t.Fatal(err)
		}
	}
	s := Sequence{}
	s.Push(c)
	s.Unshift(a)
	if !s.Every(func(p Period, i int) bool { return s.IndexOf(p) == i }) || !s.Some(func(p Period, _ int) bool { return p.Equals(c) }) {
		t.Fatal(s)
	}
	if len(s.Map(func(p Period, _ int) Period { return p }).Filter(func(p Period, _ int) bool { return p.Equals(a) })) != 1 {
		t.Fatal(s)
	}
	s.Clear()
	if len(s) != 0 {
		t.Fatal(s)
	}
	if _, err := PointFromDateString("2024-02-29", time.UTC); err != nil {
		t.Fatal(err)
	}
}

func TestRepeatedHour(t *testing.T) {
	z, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// 01:30 happens twice on 31 October 2004. This is the second pass.
	s := time.Date(2004, 10, 31, 6, 30, 0, 0, time.UTC).In(z)
	day := Duration{Days: 1}
	p, err := After(s, day, 0)
	if err != nil || !p.start.Equal(s) || p.TimeDuration() != 86400 {
		t.Fatal(p, err)
	}
	if p, err = p.MoveEndDate(day); err != nil || !p.start.Equal(s) {
		t.Fatal(p, err)
	}
	short, err := FromDate(s, s.Add(20*time.Minute), 0)
	if err != nil {
		t.Fatal(err)
	}
	if d := short.DateInterval(); d != (Duration{Clock: 20 * time.Minute}) {
		t.Fatal(d)
	}
}

func TestQuarterAndSemester(t *testing.T) {
	for m := time.January; m <= time.December; m++ {
		p := Point(time.Date(2024, m, 15, 12, 0, 0, 0, time.UTC))
		for u, width := range map[Unit]int{Quarter: 3, Semester: 6} {
			got, err := p.Unit(u, 0)
			first := time.Month((int(m)-1)/width*width + 1)
			want := time.Date(2024, first, 1, 0, 0, 0, 0, time.UTC)
			if err != nil || !got.start.Equal(want) || !got.end.Equal(want.AddDate(0, width, 0)) {
				t.Fatal(m, u, got, err)
			}
		}
	}
}

func TestSnapToISOYear(t *testing.T) {
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	for _, c := range [][2]time.Time{
		{day(2024, 6, 15), day(2024, 12, 30)},
		{day(2024, 12, 30), day(2024, 12, 30)},
		{day(2025, 12, 29), day(2025, 12, 29)},
		{day(2024, 1, 1), day(2024, 1, 1)},
	} {
		p, err := FromDate(day(2023, 5, 5), c[0], 0)
		if err != nil {
			t.Fatal(err)
		}
		got, err := p.SnapTo(ISOYear)
		if err != nil || !got.start.Equal(day(2023, 1, 2)) || !got.end.Equal(c[1]) {
			t.Fatal(c, got, err)
		}
	}
}

func TestSkippedDay(t *testing.T) {
	z, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Fatal(err)
	}
	// Samoa had no 30 December 2011.
	s := time.Date(2011, 12, 29, 23, 0, 0, 0, z)
	p, err := FromDate(s, s.Add(90*time.Minute), 0)
	if err != nil {
		t.Fatal(err)
	}
	if d := p.DateInterval(); d != (Duration{Clock: 90 * time.Minute}) {
		t.Fatal(d)
	}
}
