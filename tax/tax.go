// Package tax knows the rates. Codes come from the old order system.
package tax

import "harbour/money"

var rates = map[string]float64{"S": 0.20, "R": 0.05, "Z": 0, "F": 0.125}

// On returns the tax on an amount. Unknown codes count as standard.
func On(net money.Amount, code string) money.Amount {
	rate, ok := rates[code]
	if !ok {
		rate = rates["S"]
	}
	return net.Times(rate)
}
