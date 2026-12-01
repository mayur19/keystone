// Package calendar implements working-time arithmetic over a weekly pattern
// of work intervals (SPEC section 4).
//
// The two normalisation rules matter everywhere:
//
//   - A start-type instant is moved forward to the next moment at which work
//     can begin (NextWorkStart).
//   - A finish-type instant is moved backward to the last moment at which
//     work was being done (PrevWorkEnd).
//
// So with a 08:00-12:00, 13:00-17:00 day, 12:00 is a valid finish but not a
// valid start; the matching start is 13:00.
package calendar

import (
	"errors"
	"time"

	"keystone/internal/errs"
	"keystone/internal/model"
)

const dayMinutes = 24 * 60

// maxScanDays bounds every search so that a calendar with very little
// working time cannot loop forever.
const maxScanDays = 366 * 50

// ErrNoWorkTime is returned when a search runs past maxScanDays.
var ErrNoWorkTime = errors.New("calendar: no working time within search horizon")

// Calendar is a compiled, immutable working calendar.
type Calendar struct {
	id         string
	week       [7][]model.Interval
	weekTotal  int
	exceptions map[int64][]model.Interval // keyed by day number since epoch
}

// Compile turns a calendar definition into a Calendar.
func Compile(def model.CalendarDef) (*Calendar, error) {
	c := &Calendar{id: def.ID}
	for wd := 0; wd < 7; wd++ {
		ivs := make([]model.Interval, len(def.Week[wd]))
		copy(ivs, def.Week[wd])
		c.week[wd] = ivs
		for _, iv := range ivs {
			c.weekTotal += iv.Minutes()
		}
	}
	if c.weekTotal == 0 {
		return nil, ErrNoWorkTime
	}
	if len(def.Exceptions) > 0 {
		return nil, errs.NotImplemented("KS-012", "calendar exceptions (holidays and extra work days)")
	}
	return c, nil
}

// MustCompile is Compile for tests and fixed calendars; it panics on error.
func MustCompile(def model.CalendarDef) *Calendar {
	c, err := Compile(def)
	if err != nil {
		panic(err)
	}
	return c
}

// ID returns the calendar's identifier.
func (c *Calendar) ID() string { return c.id }

// Standard returns the definition of the conventional five-day calendar:
// Monday to Friday, 08:00-12:00 and 13:00-17:00, eight hours a day.
func Standard(id string) model.CalendarDef {
	day := []model.Interval{{Start: 8 * 60, End: 12 * 60}, {Start: 13 * 60, End: 17 * 60}}
	var d model.CalendarDef
	d.ID = id
	d.Name = "Standard 5x8"
	for wd := time.Monday; wd <= time.Friday; wd++ {
		d.Week[wd] = day
	}
	return d
}

func dayNumber(t time.Time) int64 {
	return t.Unix() / (dayMinutes * 60)
}

func dayStart(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func minuteOfDay(t time.Time) int {
	return t.Hour()*60 + t.Minute()
}

// intervals returns the work intervals for the day containing t.
func (c *Calendar) intervals(t time.Time) []model.Interval {
	if ivs, ok := c.exceptions[dayNumber(t)]; ok {
		return ivs
	}
	return c.week[t.Weekday()]
}

func at(day time.Time, minute int) time.Time {
	return day.Add(time.Duration(minute) * time.Minute)
}

// NextWorkStart returns the earliest instant >= t at which work can start.
func (c *Calendar) NextWorkStart(t time.Time) (time.Time, error) {
	t = t.UTC().Truncate(time.Minute)
	day := dayStart(t)
	m := minuteOfDay(t)
	for i := 0; i < maxScanDays; i++ {
		for _, iv := range c.intervals(day) {
			if m < iv.End {
				if m < iv.Start {
					m = iv.Start
				}
				return at(day, m), nil
			}
		}
		day = day.AddDate(0, 0, 1)
		m = 0
	}
	return time.Time{}, ErrNoWorkTime
}

// PrevWorkEnd returns the latest instant <= t at which work was in progress
// immediately before. It is the finish-type normalisation of t.
func (c *Calendar) PrevWorkEnd(t time.Time) (time.Time, error) {
	t = t.UTC().Truncate(time.Minute)
	day := dayStart(t)
	m := minuteOfDay(t)
	for i := 0; i < maxScanDays; i++ {
		ivs := c.intervals(day)
		for j := len(ivs) - 1; j >= 0; j-- {
			iv := ivs[j]
			if m > iv.Start {
				if m > iv.End {
					m = iv.End
				}
				return at(day, m), nil
			}
		}
		day = day.AddDate(0, 0, -1)
		m = dayMinutes
	}
	return time.Time{}, ErrNoWorkTime
}

// Add moves forward from t by the given number of working minutes and
// returns a finish-type instant. A negative amount moves backward (see Sub).
// Adding zero returns t unchanged.
func (c *Calendar) Add(t time.Time, minutes int) (time.Time, error) {
	if minutes < 0 {
		return c.Sub(t, -minutes)
	}
	if minutes == 0 {
		return t, nil
	}
	cur, err := c.NextWorkStart(t)
	if err != nil {
		return time.Time{}, err
	}
	day := dayStart(cur)
	m := minuteOfDay(cur)
	left := minutes
	for i := 0; i < maxScanDays; i++ {
		for _, iv := range c.intervals(day) {
			if m >= iv.End {
				continue
			}
			from := iv.Start
			if m > from {
				from = m
			}
			avail := iv.End - from
			if left <= avail {
				return at(day, from+left), nil
			}
			left -= avail
		}
		day = day.AddDate(0, 0, 1)
		m = 0
	}
	return time.Time{}, ErrNoWorkTime
}

// Sub moves backward from t by the given number of working minutes and
// returns a start-type instant. A negative amount moves forward.
func (c *Calendar) Sub(t time.Time, minutes int) (time.Time, error) {
	if minutes < 0 {
		return c.Add(t, -minutes)
	}
	if minutes == 0 {
		return t, nil
	}
	cur, err := c.PrevWorkEnd(t)
	if err != nil {
		return time.Time{}, err
	}
	day := dayStart(cur)
	m := minuteOfDay(cur)
	left := minutes
	for i := 0; i < maxScanDays; i++ {
		ivs := c.intervals(day)
		for j := len(ivs) - 1; j >= 0; j-- {
			iv := ivs[j]
			if m <= iv.Start {
				continue
			}
			to := iv.End
			if m < to {
				to = m
			}
			avail := to - iv.Start
			if left <= avail {
				return at(day, to-left), nil
			}
			left -= avail
		}
		day = day.AddDate(0, 0, -1)
		m = dayMinutes
	}
	return time.Time{}, ErrNoWorkTime
}

// WorkBetween returns the working minutes in [a, b). The result is negative
// when b is before a.
func (c *Calendar) WorkBetween(a, b time.Time) int {
	if b.Before(a) {
		return -c.WorkBetween(b, a)
	}
	a = a.UTC().Truncate(time.Minute)
	b = b.UTC().Truncate(time.Minute)
	total := 0
	day := dayStart(a)
	last := dayStart(b)
	for !day.After(last) {
		lo, hi := 0, dayMinutes
		if day.Equal(dayStart(a)) {
			lo = minuteOfDay(a)
		}
		if day.Equal(last) {
			hi = minuteOfDay(b)
		}
		for _, iv := range c.intervals(day) {
			s, e := iv.Start, iv.End
			if s < lo {
				s = lo
			}
			if e > hi {
				e = hi
			}
			if e > s {
				total += e - s
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	return total
}
