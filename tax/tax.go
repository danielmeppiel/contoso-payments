// Package tax knows the rates. Codes come from the old order system.
package tax

import (
	"time"

	"harbour/money"
)

// rates: R is reduced, Z is zero, F is the flat rate for hire.
var rates = map[string]float64{"R": 0.05, "Z": 0, "F": 0.125}

// standard changes with the government.
var standard = []struct {
	from string
	rate float64
}{
	{"1991-04-01", 0.175},
	{"2008-12-01", 0.15},
	{"2010-01-01", 0.175},
	{"2011-01-04", 0.20},
}

// Rate is the rate on a day. Unknown codes count as standard.
func Rate(code string, day time.Time) float64 {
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

// On returns the tax on a net amount.
func On(net money.Amount, code string, day time.Time) money.Amount {
	return net.Times(Rate(code, day))
}

// Within returns the tax that a gross amount contains.
func Within(gross money.Amount, code string, day time.Time) money.Amount {
	rate := Rate(code, day)
	return gross.Share(rate, 1+rate)
}
