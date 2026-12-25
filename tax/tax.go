// Package tax knows the rates. Codes come from the old order system.
package tax

import (
	"math/big"

	"harbour/money"
)

var rates = map[string]*big.Rat{
	"S": big.NewRat(20, 100),
	"R": big.NewRat(5, 100),
	"Z": big.NewRat(0, 1),
	"F": big.NewRat(125, 1000),
}

// On returns the tax on an amount, rounded to a whole penny. Unknown codes count as standard.
func On(net money.Amount, code string) money.Amount {
	rate, ok := rates[code]
	if !ok {
		rate = rates["S"]
	}
	// A rate below one keeps the tax within the range of the net amount.
	t, _ := money.Round(new(big.Rat).Mul(net.Pounds(), rate))
	return t
}
