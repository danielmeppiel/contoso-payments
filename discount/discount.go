// Package discount applies what sales agreed with a customer.
//
// Everything here is in exact pounds. Nothing is rounded before the last discount is off.
package discount

import "harbour/exact"

// classes are the trade classes: percent off everything.
var classes = map[string]exact.Number{
	"A": exact.Ratio(75, 10),
	"B": exact.Of(5),
	"C": exact.Ratio(25, 10),
}

// Percent takes p percent off.
func Percent(pounds, p exact.Number) exact.Number {
	return pounds.Minus(pounds.Percent(p))
}

// Class takes off what the customer's trade class gets. Unknown classes get nothing.
func Class(pounds exact.Number, class string) exact.Number {
	return Percent(pounds, classes[class])
}

// Volume gives 2.5 percent from 1,000 pounds and 4 percent from 10,000.
func Volume(pounds exact.Number) exact.Number {
	switch {
	case pounds.Cmp(exact.Of(10000)) >= 0:
		return Percent(pounds, exact.Of(4))
	case pounds.Cmp(exact.Of(1000)) >= 0:
		return Percent(pounds, exact.Ratio(25, 10))
	}
	return pounds
}

// All applies everything in the agreed order: the item's own discount, the
// customer's class, and then volume, which counts what is left by then.
func All(pounds, percent exact.Number, class string) exact.Number {
	return Volume(Class(Percent(pounds, percent), class))
}
