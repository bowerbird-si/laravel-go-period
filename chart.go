package period

import (
	"io"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Row pairs a chart label with one or more periods.
type Row struct {
	Label string   `json:"label"`
	Item  Sequence `json:"item"`
}

// Dataset contains ordered chart rows.
type Dataset []Row

// Alignment selects the padding side of chart labels.
type Alignment uint8

const (
	Left Alignment = iota
	Center
	Right
)

// ChartConfig controls plain-text GanttChart output.
type ChartConfig struct {
	Width, Gap, Margin                                                  int
	Alignment                                                           Alignment
	StartIncluded, StartExcluded, EndIncluded, EndExcluded, Body, Space rune
}

// DefaultChart returns the plain-text GanttChartConfig defaults.
func DefaultChart() ChartConfig { return ChartConfig{60, 1, 1, Left, '[', '(', ']', ')', '-', ' '} }

// Length implements Dataset::length. Enclose every item, returning no period for an empty collection.
func (d Dataset) Length() (Period, bool) {
	var span Period
	found := false
	for _, row := range d {
		if p, ok := row.Item.Length(); ok {
			if found {
				span = span.Merge(p)
			} else {
				span = p
				found = true
			}
		}
	}
	return span, found
}

// LabelMaxLength implements Dataset::labelMaxLength.
func (d Dataset) LabelMaxLength() int {
	width := 0
	for _, r := range d {
		width = max(width, len(r.Label))
	}
	return width
}

// Labels implements Dataset::labels.
func (d Dataset) Labels() []string {
	r := make([]string, len(d))
	for i, v := range d {
		r[i] = v.Label
	}
	return r
}

// Items implements Dataset::items.
func (d Dataset) Items() []Sequence {
	r := make([]Sequence, len(d))
	for i, v := range d {
		r[i] = v.Item
	}
	return r
}

// Stroke writes each chart row using the shared interval scale.
func (c ChartConfig) Stroke(w io.Writer, d Dataset) error {
	if w == nil || c.Width < 1 || c.Width > 4096 || c.Margin < 0 || c.Margin > 4096 || c.Gap < 0 || c.Gap > 4096 || len(d) > 10000 || d.LabelMaxLength() > 4096 {
		return ErrLimit
	}
	span, ok := d.Length()
	if ok && span.TimeDuration() == 0 {
		return ErrInterval
	}
	unit := float64(c.Width) / float64(max(span.TimeDuration(), 1))
	size := d.LabelMaxLength()
	budget := 16000000
	for _, row := range d {
		budget -= c.Margin + c.Gap + size + c.Width
		if budget < 0 {
			return ErrLimit
		}
		if !utf8.ValidString(row.Label) || strings.ContainsAny(row.Label, "\r\n\x1b") {
			return ErrFormat
		}
		pad := size - len(row.Label)
		left := 0
		if c.Alignment == Left {
			left = pad
		} else if c.Alignment == Center {
			left = pad / 2
		}
		line := make([]rune, c.Width)
		for i := range line {
			line[i] = c.Space
		}
		for _, p := range row.Item {
			a := min(c.Width-1, int(math.Floor(float64(p.start.Unix()-span.start.Unix())*unit)))
			b := min(c.Width, max(a+1, int(math.Ceil(float64(p.end.Unix()-span.start.Unix())*unit))))
			budget -= b - a
			if budget < 0 {
				return ErrLimit
			}
			for j := a; j < b; j++ {
				line[j] = c.Body
			}
			line[a] = c.StartExcluded
			if p.b.IsStartIncluded() {
				line[a] = c.StartIncluded
			}
			line[b-1] = c.EndExcluded
			if p.b.IsEndIncluded() {
				line[b-1] = c.EndIncluded
			}
		}
		_, err := io.WriteString(w, strings.Repeat(" ", c.Margin+left)+row.Label+strings.Repeat(" ", c.Gap+pad-left)+string(line)+"\n")
		if err != nil {
			return err
		}
	}
	return nil
}

// Labels generates decimal, Roman or alphabetic chart labels.
type Labels struct {
	Start                 int
	Latin                 string
	Roman, Lower, Reverse bool
	Prefix, Suffix        string
}

// Generate returns a bounded series of chart labels.
func (l Labels) Generate(n int) ([]string, error) {
	if n < 0 || n > 10000 || len(l.Latin) > 128 || len(l.Prefix) > 128 || len(l.Suffix) > 128 || l.Start > 1000000 || l.Start < -1000000 {
		return nil, ErrLimit
	}
	letters := []byte(l.Latin)
	for _, v := range letters {
		if !(v >= 'A' && v <= 'Z' || v >= 'a' && v <= 'z') {
			return nil, ErrFormat
		}
	}
	out := make([]string, n)
	for i := range n {
		value := l.Start + i
		label := strconv.Itoa(value)
		if len(letters) > 0 {
			label = string(letters)
			for j := len(letters) - 1; j >= 0; j-- {
				if letters[j] != 'Z' && letters[j] != 'z' {
					letters[j]++
					break
				}
				letters[j] -= 25
				if j == 0 {
					letters = append([]byte{letters[0]}, letters...)
				}
			}
		} else if l.Roman {
			if value > 3999 {
				return nil, ErrFormat
			}
			label = ""
			for j, v := range []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1} {
				for value >= v {
					value -= v
					label += []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}[j]
				}
			}
		}
		index := i
		if l.Reverse {
			index = n - 1 - i
		}
		formatted, err := l.Format(label)
		if err != nil {
			return nil, err
		}
		out[index] = formatted
	}
	return out, nil
}

// DatasetFromItems pairs sequences with generated chart labels.
func DatasetFromItems(items []Sequence, l Labels) (Dataset, error) {
	labels, err := l.Generate(len(items))
	if err != nil {
		return nil, err
	}
	data := make(Dataset, len(items))
	for i, v := range items {
		data[i] = Row{labels[i], v}
	}
	return data, nil
}

// Format applies Roman letter case and AffixLabel decoration to existing text.
func (l Labels) Format(label string) (string, error) {
	if len(l.Prefix) > 128 || len(l.Suffix) > 128 || len(label) > 4096 {
		return "", ErrLimit
	}
	if strings.ContainsAny(l.Prefix+l.Suffix, "\r\n") {
		return "", ErrFormat
	}
	if l.Roman && l.Latin == "" {
		if l.Lower {
			label = strings.ToLower(label)
		} else {
			label = strings.ToUpper(label)
		}
	}
	return l.Prefix + label + l.Suffix, nil
}
