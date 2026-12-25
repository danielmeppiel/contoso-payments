// Package currency converts pounds for customers and suppliers abroad.
package currency

import (
	"fmt"

	"harbour/exact"
	"harbour/money"
)

// house are our own rates: foreign money for one pound. The order system may send
// the rate of the day instead.
var house = map[string]exact.Number{
	"EUR": exact.Ratio(115, 100),
	"USD": exact.Ratio(16, 10),
	"NOK": exact.Ratio(875, 100),
	"JPY": exact.Ratio(1285, 10),
}

// Rate returns the rate for a currency. No currency, or pounds, gives 0.
func Rate(code string, today exact.Number) (exact.Number, error) {
	if code == "" || code == "GBP" {
		return exact.Number{}, nil
	}
	rate, ok := house[code]
	if !ok {
		return rate, fmt.Errorf("we don't deal in %q", code)
	}
	if today.Float() != 0 {
		rate = today
	}
	if f := rate.Float(); f < 0.01 || f > 1000 {
		return rate, fmt.Errorf("rate of %v for %s", f, code)
	}
	return rate, nil
}

// FromPounds converts an amount into foreign money and writes it as people write it
// there. It is rounded once, to a hundredth. There is nothing smaller than a yen.
func FromPounds(a money.Amount, rate exact.Number, code string) string {
	foreign := a.Exact().Times(rate)
	if code == "JPY" {
		return money.Group(foreign.Round(0).String())
	}
	return money.Hundredths(foreign.Round(2))
}

// ToPounds converts foreign money into exact pounds. A rate of 0 means that it is
// pounds already.
func ToPounds(foreign, rate exact.Number) exact.Number {
	if rate.Sign() == 0 {
		return foreign
	}
	return foreign.Over(rate)
}
