// Package currency converts pounds for customers and suppliers abroad.
package currency

import (
	"fmt"

	"harbour/money"
)

// house are our own rates: foreign money for one pound. The order system may send
// the rate of the day instead.
var house = map[string]float64{
	"EUR": 1.15,
	"USD": 1.6,
	"NOK": 8.75,
	"JPY": 128.5,
}

// Rate returns the rate for a currency. No currency, or pounds, gives 0.
func Rate(code string, today float64) (float64, error) {
	if code == "" || code == "GBP" {
		return 0, nil
	}
	rate, ok := house[code]
	if !ok {
		return 0, fmt.Errorf("we don't deal in %q", code)
	}
	if today != 0 {
		rate = today
	}
	if rate < 0.01 || rate > 1000 {
		return 0, fmt.Errorf("rate of %v for %s", rate, code)
	}
	return rate, nil
}

// FromPounds converts pounds into foreign money.
func FromPounds(a money.Amount, rate float64) money.Amount { return a.Times(rate) }

// ToPounds converts foreign money into pounds. A rate of 0 means that it is pounds already.
func ToPounds(a money.Amount, rate float64) money.Amount {
	if rate == 0 {
		return a
	}
	return a.Share(1, rate)
}

// Print writes an amount as people write it there. There is nothing smaller than a yen.
func Print(a money.Amount, code string) string {
	if code == "JPY" {
		s := fmt.Sprintf("%.0f", float64(a))
		if s == "-0" {
			s = "0"
		}
		return money.Group(s)
	}
	return a.String()
}
