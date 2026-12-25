// Package discount applies what sales agreed with a customer.
package discount

import "harbour/money"

// classes are the trade classes: percent off everything.
var classes = map[string]float64{"A": 7.5, "B": 5, "C": 2.5}

// Percent takes p percent off.
func Percent(a money.Amount, p float64) money.Amount {
	return a - a.Times(p/100)
}

// Class takes off what the customer's trade class gets. Unknown classes get nothing.
func Class(a money.Amount, class string) money.Amount {
	return Percent(a, classes[class])
}

// Volume gives 2.5 percent from 1,000 pounds and 4 percent from 10,000.
func Volume(a money.Amount) money.Amount {
	switch {
	case a.AtLeast(10000):
		return Percent(a, 4)
	case a.AtLeast(1000):
		return Percent(a, 2.5)
	}
	return a
}

// All applies everything in the agreed order: the item's own discount, the
// customer's class, and then volume, which counts what is left by then.
func All(a money.Amount, percent float64, class string) money.Amount {
	return Volume(Class(Percent(a, percent), class))
}
