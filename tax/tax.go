// Package tax knows the rates. Codes come from the old order system.
package tax

import (
	"time"

	"harbour/exact"
	"harbour/money"
)

// rates in percent: R is reduced, Z is zero, F is the flat rate for hire.
var rates = map[string]exact.Number{"R": exact.Of(5), "Z": exact.Of(0), "F": exact.Ratio(125, 10)}

// standard changes with the government.
var standard = []struct {
	from string
	rate exact.Number
}{
	{"1991-04-01", exact.Ratio(175, 10)},
	{"2008-12-01", exact.Of(15)},
	{"2010-01-01", exact.Ratio(175, 10)},
	{"2011-01-04", exact.Of(20)},
}

// Rate is the rate on a day, in percent. Unknown codes count as standard.
func Rate(code string, day time.Time) exact.Number {
	if rate, ok := rates[code]; ok {
		return rate
	}
	rate := standard[0].rate
	for _, s := range standard {
		if day.Format("2006-01-02") >= s.from {
			rate = s.rate
		}
	}
	return rate
}

// On returns the tax on a net amount, rounded.
func On(net money.Amount, code string, day time.Time) money.Amount {
	return money.Round(net.Exact().Percent(Rate(code, day)))
}

// Within returns the tax that a gross amount contains, rounded.
func Within(gross money.Amount, code string, day time.Time) money.Amount {
	rate := Rate(code, day)
	return money.Round(gross.Exact().Times(rate).Over(rate.Plus(exact.Of(100))))
}
