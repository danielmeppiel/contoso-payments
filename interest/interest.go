// Package interest charges for late payment, day by day.
package interest

import (
	"time"

	"harbour/money"
)

// yearly is the lawful rate in percent: eight above the Bank of England's.
var yearly = []struct {
	from    string
	percent float64
}{
	{"2008-07-01", 13},
	{"2009-01-01", 10},
	{"2009-07-01", 8.5},
	{"2017-01-01", 8.25},
	{"2018-01-01", 8.5},
	{"2019-01-01", 8.75},
	{"2020-07-01", 8.1},
	{"2022-07-01", 9.25},
	{"2023-01-01", 11.5},
	{"2023-07-01", 13},
}

// Percent is the yearly rate that holds on a day.
func Percent(day time.Time) float64 {
	percent := yearly[0].percent
	for _, y := range yearly {
		if day.Format("2006-01-02") >= y.from {
			percent = y.percent
		}
	}
	return percent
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
func For(a money.Amount, due, until time.Time) money.Amount {
	var sum money.Amount
	if a <= 0 {
		return sum
	}
	for day := 1; day <= Days(due, until); day++ {
		sum += a.Times(Percent(due.AddDate(0, 0, day)) / 100 / 365)
	}
	return sum
}
