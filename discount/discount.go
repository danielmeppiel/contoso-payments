// Package discount applies what sales agreed with a customer.
package discount

import "harbour/money"

// Percent takes p percent off.
func Percent(a money.Amount, p float64) money.Amount {
	return a - a.Times(p/100)
}

// Volume gives 2.5 percent from 1,000 pounds and 4 percent from 10,000.
func Volume(a money.Amount) money.Amount {
	switch {
	case a >= 10000:
		return Percent(a, 4)
	case a >= 1000:
		return Percent(a, 2.5)
	}
	return a
}
