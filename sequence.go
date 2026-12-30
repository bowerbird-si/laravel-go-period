package period

import (
	"errors"
	"slices"
)

// Sequence keeps input order unless explicitly sorted.
type Sequence []Period

// ErrIndex reports an inaccessible sequence position.
var ErrIndex = errors.New("period index outside sequence")

func (s Sequence) offset(i int) int {
	if i < 0 {
		i += len(s)
	}
	return i
}

// Get implements Sequence::get. Read a period by position, counting negative indexes from the end.
func (s Sequence) Get(i int) (Period, error) {
	i = s.offset(i)
	if i < 0 || i >= len(s) {
		return Period{}, ErrIndex
	}
	return s[i], nil
}

// Set implements Sequence::set.
func (s Sequence) Set(i int, p Period) error {
	if _, err := s.Get(i); err != nil {
		return err
	}
	s[s.offset(i)] = p
	return nil
}

// Insert implements Sequence::insert.
func (s *Sequence) Insert(i int, p ...Period) error {
	i = s.offset(i)
	if i < 0 || i > len(*s) {
		return ErrIndex
	}
	*s = slices.Insert(*s, i, p...)
	return nil
}

// Remove implements Sequence::remove.
func (s *Sequence) Remove(i int) (Period, error) {
	p, err := s.Get(i)
	if err == nil {
		i = s.offset(i)
		*s = slices.Delete(*s, i, i+1)
	}
	return p, err
}

// Unshift implements Sequence::unshift.
func (s *Sequence) Unshift(p ...Period) { *s = slices.Insert(*s, 0, p...) }

// Push implements Sequence::push.
func (s *Sequence) Push(p ...Period) { *s = append(*s, p...) }

// Clear implements Sequence::clear.
func (s *Sequence) Clear() { *s = Sequence{} }

// IndexOf implements Sequence::indexOf.
func (s Sequence) IndexOf(p Period) int { return slices.IndexFunc(s, p.Equals) }

// Contains implements Sequence::contains. Check containment with the endpoint rules of league/period 5.4.
func (s Sequence) Contains(ps ...Period) bool {
	for _, p := range ps {
		if s.IndexOf(p) < 0 {
			return false
		}
	}
	return len(ps) > 0
}

// Some implements Sequence::some.
func (s Sequence) Some(f func(Period, int) bool) bool {
	for i, p := range s {
		if f(p, i) {
			return true
		}
	}
	return false
}

// Every implements Sequence::every. Require a nonempty sequence and a match at every position.
func (s Sequence) Every(f func(Period, int) bool) bool {
	for i, p := range s {
		if !f(p, i) {
			return false
		}
	}
	return len(s) > 0
}

// Filter implements Sequence::filter.
func (s Sequence) Filter(f func(Period, int) bool) Sequence {
	r := Sequence{}
	for i, p := range s {
		if f(p, i) {
			r = append(r, p)
		}
	}
	return r
}

// Map implements Sequence::map.
func (s Sequence) Map(f func(Period, int) Period) Sequence {
	r := make(Sequence, len(s))
	for i, p := range s {
		r[i] = f(p, i)
	}
	return r
}

// Reduce folds periods in insertion order.
func Reduce[T any](s Sequence, a T, f func(T, Period, int) T) T {
	for i, p := range s {
		a = f(a, p, i)
	}
	return a
}

// Sort implements Sequence::sort.
func (s Sequence) Sort(f func(Period, Period) int) { slices.SortStableFunc(s, f) }

// Sorted implements Sequence::sorted. Return a stable sorted copy.
func (s Sequence) Sorted(f func(Period, Period) int) Sequence {
	r := slices.Clone(s)
	r.Sort(f)
	return r
}
func byStart(a, b Period) int { return a.start.Compare(b.start) }

// Length implements Sequence::length. Enclose every item, returning no period for an empty collection.
func (s Sequence) Length() (Period, bool) {
	if len(s) == 0 {
		return Period{}, false
	}
	return s[0].Merge(s[1:]...), true
}

// TotalTimeDuration implements Sequence::totalTimeDuration.
func (s Sequence) TotalTimeDuration() int64 {
	return Reduce(s, int64(0), func(n int64, p Period, _ int) int64 { return n + p.TimeDuration() })
}

// Unions implements Sequence::unions. Merge overlapping runs in chronological order.
func (s Sequence) Unions() Sequence {
	r := Sequence{}
	for _, p := range s.Sorted(byStart) {
		i := len(r) - 1
		if i >= 0 && r[i].Overlaps(p) {
			r[i] = r[i].Merge(p)
		} else {
			r = append(r, p)
		}
	}
	return r
}

// Gaps implements Sequence::gaps. Find the time between successive non-overlapping intervals.
func (s Sequence) Gaps() (Sequence, error) {
	r := Sequence{}
	var cur Period
	for i, p := range s.Sorted(byStart) {
		if i == 0 {
			cur = p
			continue
		}
		if !cur.Overlaps(p) {
			g, err := cur.Gap(p)
			if err != nil {
				return nil, err
			}
			r = append(r, g)
		}
		if !cur.Contains(p) {
			cur = p
		}
	}
	return r, nil
}

// Intersections implements Sequence::intersections. Find common intervals in chronological order.
func (s Sequence) Intersections() (Sequence, error) {
	r := Sequence{}
	var cur Period
	prev := false
	seen := map[Period]bool{}
	key := func(p Period) Period { p.start = p.start.UTC(); p.end = p.end.UTC(); return p }
	for i, p := range s.Sorted(byStart) {
		if i == 0 {
			cur = p
			continue
		}
		contained := cur.Contains(p)
		if !seen[key(cur)] && (cur.Overlaps(p) || contained && prev) {
			v, err := cur.Intersect(p)
			if err != nil {
				return nil, err
			}
			r = append(r, v)
			seen[key(v)] = true
		}
		prev = contained
		if !contained {
			cur = p
		}
	}
	return r, nil
}

// Subtract implements Sequence::subtract. Remove each supplied interval in order, preserving the remaining pieces.
func (s Sequence) Subtract(others Sequence) (Sequence, error) {
	budget := 1000000
	for _, p := range others {
		budget -= len(s) + 1
		if budget < 0 {
			return nil, ErrLimit
		}
		r := Sequence{}
		for _, q := range s {
			if !q.Overlaps(p) {
				r = append(r, q)
				continue
			}
			parts, err := q.Diff(p)
			if err != nil {
				return nil, err
			}
			for _, part := range parts {
				if q.Overlaps(part) {
					r = append(r, part)
				}
			}
		}
		s = r
	}
	return s, nil
}
