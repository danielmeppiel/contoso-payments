// Package interest charges for late payment, day by day.
package interest

import (
	"time"

	"harbour/exact"
	"harbour/money"
)

// yearly is the lawful rate in hundredths of a percent: eight percent above the Bank of
// England's.
var yearly = []struct {
	from string
	rate int64
}{
	{"2008-07-01", 1300},
	{"2009-01-01", 1000},
	{"2009-07-01", 850},
	{"2017-01-01", 825},
	{"2018-01-01", 850},
	{"2019-01-01", 875},
	{"2020-07-01", 810},
	{"2022-07-01", 925},
	{"2023-01-01", 1150},
	{"2023-07-01", 1300},
}

// Rate is the yearly rate that holds on a day, in hundredths of a percent.
func Rate(day time.Time) int64 {
	rate := yearly[0].rate
	for _, y := range yearly {
		if day.Format("2006-01-02") >= y.from {
			rate = y.rate
		}
	}
	return rate
}

// Days counts the days that an amount is late.
func Days(due, until time.Time) int {
	if !until.After(due) {
		return 0
	}
	return int(until.Sub(due).Hours() / 24)
}

// For is the interest on an amount that was due on one day and is still open on
// another. A year has 365 days here, even a leap year: that's how our terms put it.
// All days are added up exactly, and the sum is rounded once.
func For(a money.Amount, due, until time.Time) money.Amount {
	if a <= 0 {
		return 0
	}
	var rates int64
	for day := 1; day <= Days(due, until); day++ {
		rates += Rate(due.AddDate(0, 0, day))
	}
	return money.Round(a.Exact().Times(exact.Ratio(rates, 100*100*365)))
}
