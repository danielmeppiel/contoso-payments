package interest

import (
	"testing"
	"time"

	"harbour/money"
)

func TestRoundedOnce(t *testing.T) {
	date := func(s string) time.Time {
		day, err := time.Parse("2006-01-02", s)
		if err != nil {
			t.Fatal(err)
		}
		return day
	}
	for _, c := range []struct {
		pence      money.Amount
		due, until string
		want       money.Amount
	}{
		{100, "2011-05-01", "2011-06-30", 1},      // 60 days of 0.023 pence
		{36500, "2009-06-29", "2009-07-02", 27},   // 10 + 8.5 + 8.5 pence
		{18250, "2009-06-30", "2009-07-02", 8},    // 8.5 pence
		{18250, "2009-07-01", "2009-07-07", 26},   // 25.5 pence
		{73000, "2012-01-01", "2013-01-01", 6222}, // 366 days of 17 pence
		{-73000, "2012-01-01", "2013-01-01", 0},
	} {
		if got := For(c.pence, date(c.due), date(c.until)); got != c.want {
			t.Errorf("%v from %s to %s: %v", c.pence, c.due, c.until, got)
		}
	}
}
