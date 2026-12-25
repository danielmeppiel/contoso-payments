// Package tax knows the rates. Codes come from the old order system.
package tax

import (
	"math/big"

	"harbour/money"
)

var rates = map[string]money.Wide{
	"S": money.Ratio(big.NewRat(20, 100)),
	"R": money.Ratio(big.NewRat(5, 100)),
	"Z": money.Ratio(big.NewRat(0, 1)),
	"F": money.Ratio(big.NewRat(125, 1000)),
}

func rate(code string) money.Wide {
	if r, ok := rates[code]; ok {
		return r
	}
	return rates["S"]
}

// On returns the tax on an amount, rounded to a whole penny. Unknown codes count as standard.
func On(net money.Amount, code string) money.Amount {
	// A rate below one keeps the tax within the range of the net amount.
	t, _ := money.WideOf(net).Times(rate(code)).Amount()
	return t
}

// OnWide returns the tax on an amount of any size, rounded to a whole penny.
func OnWide(net money.Wide, code string) money.Wide {
	return net.Times(rate(code)).Round()
}
