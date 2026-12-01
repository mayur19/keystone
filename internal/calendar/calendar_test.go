package calendar

import (
	"errors"
	"testing"
	"time"

	"keystone/internal/errs"
	"keystone/internal/model"
)

func tm(s string) time.Time {
	t, err := time.Parse(model.TimeLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func std() *Calendar { return MustCompile(Standard("STD")) }

func TestNextWorkStart(t *testing.T) {
	c := std()
	cases := []struct{ in, want string }{
		{"2027-01-04T00:00", "2027-01-04T08:00"}, // Monday before work
		{"2027-01-04T08:00", "2027-01-04T08:00"},
		{"2027-01-04T10:30", "2027-01-04T10:30"},
		{"2027-01-04T12:00", "2027-01-04T13:00"}, // lunch
		{"2027-01-04T17:00", "2027-01-05T08:00"}, // end of day
		{"2027-01-08T17:00", "2027-01-11T08:00"}, // Friday evening -> Monday
		{"2027-01-09T09:00", "2027-01-11T08:00"}, // Saturday
	}
	for _, tc := range cases {
		got, err := c.NextWorkStart(tm(tc.in))
		if err != nil || !got.Equal(tm(tc.want)) {
			t.Errorf("NextWorkStart(%s) = %v, %v; want %s", tc.in, got.Format(model.TimeLayout), err, tc.want)
		}
	}
}

func TestPrevWorkEnd(t *testing.T) {
	c := std()
	cases := []struct{ in, want string }{
		{"2027-01-04T17:00", "2027-01-04T17:00"},
		{"2027-01-04T20:00", "2027-01-04T17:00"},
		{"2027-01-04T12:30", "2027-01-04T12:00"},
		{"2027-01-04T13:00", "2027-01-04T12:00"},
		{"2027-01-04T08:00", "2027-01-01T17:00"}, // Monday 08:00 -> previous Friday
		{"2027-01-10T12:00", "2027-01-08T17:00"}, // Sunday
	}
	for _, tc := range cases {
		got, err := c.PrevWorkEnd(tm(tc.in))
		if err != nil || !got.Equal(tm(tc.want)) {
			t.Errorf("PrevWorkEnd(%s) = %v, %v; want %s", tc.in, got.Format(model.TimeLayout), err, tc.want)
		}
	}
}

func TestAddSub(t *testing.T) {
	c := std()
	cases := []struct {
		from string
		min  int
		want string
	}{
		{"2027-01-04T08:00", 8 * 60, "2027-01-04T17:00"},
		{"2027-01-04T08:00", 40 * 60, "2027-01-08T17:00"},
		{"2027-01-04T08:00", 4 * 60, "2027-01-04T12:00"},
		{"2027-01-04T08:00", 12 * 60, "2027-01-05T12:00"},
		{"2027-01-05T13:00", 6 * 60, "2027-01-06T10:00"},
		{"2027-01-06T17:00", 16 * 60, "2027-01-08T17:00"},
		{"2027-01-04T00:00", 60, "2027-01-04T09:00"},
		{"2027-01-08T17:00", -16 * 60, "2027-01-07T08:00"},
		{"2027-01-04T17:00", 0, "2027-01-04T17:00"},
	}
	for _, tc := range cases {
		got, err := c.Add(tm(tc.from), tc.min)
		if err != nil || !got.Equal(tm(tc.want)) {
			t.Errorf("Add(%s, %d) = %v, %v; want %s", tc.from, tc.min, got.Format(model.TimeLayout), err, tc.want)
		}
	}
	subs := []struct {
		from string
		min  int
		want string
	}{
		{"2027-01-08T17:00", 40 * 60, "2027-01-04T08:00"},
		{"2027-01-11T08:00", 8 * 60, "2027-01-08T08:00"},
		{"2027-01-06T17:00", 40 * 60, "2026-12-31T08:00"},
		{"2027-01-05T13:00", 4 * 60, "2027-01-05T08:00"},
	}
	for _, tc := range subs {
		got, err := c.Sub(tm(tc.from), tc.min)
		if err != nil || !got.Equal(tm(tc.want)) {
			t.Errorf("Sub(%s, %d) = %v, %v; want %s", tc.from, tc.min, got.Format(model.TimeLayout), err, tc.want)
		}
	}
}

func TestWorkBetween(t *testing.T) {
	c := std()
	cases := []struct {
		a, b string
		want int
	}{
		{"2027-01-04T08:00", "2027-01-04T17:00", 480},
		{"2027-01-04T08:00", "2027-01-11T08:00", 2400},
		{"2027-01-06T08:00", "2027-01-04T08:00", -960},
		{"2027-01-04T11:00", "2027-01-04T14:00", 120},
		{"2027-01-08T17:00", "2027-01-11T08:00", 0},
	}
	for _, tc := range cases {
		if got := c.WorkBetween(tm(tc.a), tm(tc.b)); got != tc.want {
			t.Errorf("WorkBetween(%s, %s) = %d; want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	c := std()
	start := tm("2027-01-04T08:00")
	for m := 1; m < 5000; m += 37 {
		end, err := c.Add(start, m)
		if err != nil {
			t.Fatal(err)
		}
		if got := c.WorkBetween(start, end); got != m {
			t.Fatalf("WorkBetween after Add(%d) = %d", m, got)
		}
		back, err := c.Sub(end, m)
		if err != nil {
			t.Fatal(err)
		}
		if !back.Equal(start) {
			t.Fatalf("Sub(Add(start,%d)) = %s", m, back.Format(model.TimeLayout))
		}
	}
}

func TestTwentyFourHourCalendar(t *testing.T) {
	var d model.CalendarDef
	d.ID = "24H"
	for wd := 0; wd < 7; wd++ {
		d.Week[wd] = []model.Interval{{Start: 0, End: 1440}}
	}
	c := MustCompile(d)
	got, err := c.Add(tm("2027-01-04T17:30"), 10*60)
	if err != nil || !got.Equal(tm("2027-01-05T03:30")) {
		t.Fatalf("Add on 24h calendar = %v, %v", got, err)
	}
	back, err := c.Sub(tm("2027-01-05T00:00"), 60)
	if err != nil || !back.Equal(tm("2027-01-04T23:00")) {
		t.Fatalf("Sub across midnight = %v, %v", back, err)
	}
}

func TestExceptionsNotImplemented(t *testing.T) {
	d := Standard("STD")
	d.Exceptions = []model.Exception{{Date: tm("2027-01-06T00:00")}}
	_, err := Compile(d)
	if !errors.Is(err, errs.ErrNotImplemented) || errs.TaskOf(err) != "KS-012" {
		t.Fatalf("want KS-012 not implemented, got %v", err)
	}
}
