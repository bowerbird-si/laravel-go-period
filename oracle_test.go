package period

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"
	_ "time/tzdata"
)

func checkCalendar(t *testing.T, data json.RawMessage) bool {
	t.Helper()
	var row [2]json.RawMessage
	var c []any
	var want []any
	if json.Unmarshal(data, &row) != nil || json.Unmarshal(row[0], &c) != nil || json.Unmarshal(row[1], &want) != nil || (len(c) != 9 && len(c) != 10) {
		t.Fatal("invalid fixture")
	}
	n := func(i int) int64 { return int64(c[i].(float64)) }
	z, err := time.LoadLocation(c[0].(string))
	if err != nil {
		t.Fatal(err)
	}
	at := func(i int64) time.Time { return time.Unix(n(1)+i, n(2)*1000).In(z) }
	must := func(p Period, err error) Period {
		if err != nil {
			t.Fatal(c, err)
		}
		return p
	}
	a := must(FromDate(at(0), at(n(3)), Bounds(n(6))))
	b := must(FromDate(at(n(4)), at(n(4)+n(5)), Bounds(n(7))))
	d, err := DurationFromISO(c[8].(string))
	if err != nil {
		t.Fatal(err)
	}
	p := Point(at(0))
	u := func(v Unit) Period { return must(p.Unit(v, 0)) }
	sub, err := a.Subtract(b)
	if err != nil {
		t.Fatal(err)
	}
	cmp, err := a.DurationCompare(d)
	if err != nil {
		t.Fatal(err)
	}
	out := []any{a, b, a.Overlaps(b), a.Abuts(b), a.Meets(b), a.IsBefore(b), a.Contains(b), a.IsDuring(b), a.IsStartedBy(b), a.IsEndedBy(b), a.Merge(b), a.Union(b), sub, a.TimeDurationDiff(b), cmp, u(ISOWeek), u(ISOYear), u(Quarter), u(Semester), u(Day), must(a.SnapTo(Month)), must(a.Expand(d)), a.ToBourbaki("2006-01-02 15:04:05.000000")}
	if a.Overlaps(b) {
		v, err := a.Diff(b)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, must(a.Intersect(b)), v)
	} else {
		out = append(out, must(a.Gap(b)))
	}
	if len(c) == 10 {
		shift, err := DurationFromDateString(c[9].(string))
		if err != nil {
			t.Fatal(err)
		}
		moved, err := shift.AddTo(at(0))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, moved.UTC().Format(iso))
	}
	encoded, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var got []any
	if err = json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatal(c, "length")
	}
	// PHP 5.4.0 picks the next quarter or semester in its last month. These ports pick the one with the date.
	month := int(at(0).Month())
	for i := range got {
		if i == 17 && month%3 == 0 || i == 18 && month%6 == 0 {
			if v := u([]Unit{Quarter, Semester}[i-17]); !v.ContainsPoint(p.Time) || reflect.DeepEqual(got[i], want[i]) {
				t.Errorf("%s op %d got %v", row[0], i, got[i])
				return false
			}
			continue
		}
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Errorf("%s op %d got %v want %v", row[0], i, got[i], want[i])
			return false
		}
	}
	return true
}
func TestCalendar(t *testing.T) {
	if file := os.Getenv("PERIOD_CORPUS"); file != "" {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		count, bad := 0, 0
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			count++
			if !checkCalendar(t, sc.Bytes()) {
				bad++
			}
		}
		if err = sc.Err(); err != nil || count < 20000 {
			t.Fatal(err, count)
		}
		fmt.Println(count, "comparisons", bad, "mismatches")
		return
	}
	data, err := os.ReadFile("testdata/conformance/calendar.json")
	if err != nil {
		t.Fatal(err)
	}
	var group struct {
		Cases []struct {
			ID  string
			Out json.RawMessage
		}
	}
	if json.Unmarshal(data, &group) != nil || len(group.Cases) == 0 {
		t.Fatal("missing fixtures")
	}
	for _, c := range group.Cases {
		t.Run(c.ID, func(t *testing.T) { checkCalendar(t, c.Out) })
	}
}
func FuzzNotation(f *testing.F) {
	f.Add("2024-01-01/02")
	f.Fuzz(func(t *testing.T, s string) {
		FromISO8601(time.DateOnly, s, time.UTC, 0)
		FromBourbaki(time.DateOnly, s, time.UTC)
		FromISO80000(time.DateOnly, s, time.UTC)
	})
}
func FuzzDuration(f *testing.F) {
	f.Add("PT5M23658F")
	f.Fuzz(func(t *testing.T, s string) {
		DurationFromISO(s)
		DurationFromChrono(s)
		DurationFromTime(s)
		DurationFromDateString(s)
	})
}
