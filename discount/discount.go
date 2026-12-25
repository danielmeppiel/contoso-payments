// Package discount applies what sales agreed with a customer.
package discount

import (
	"math"
	"math/big"

	"harbour/money"
)

var (
	hundredth   = money.Ratio(big.NewRat(1, 100))
	oneThousand = big.NewRat(1000, 1)
	tenThousand = big.NewRat(10000, 1)
)

// PercentWide takes p percent off an exact amount, without rounding.
func PercentWide(a money.Wide, p float64) money.Wide {
	return a.Add(a.Times(money.Factor(p).Times(hundredth)).Neg())
}

// VolumeWide gives 2.5 percent from 1,000 pounds and 4 percent from 10,000,
// on an exact amount, without rounding.
func VolumeWide(a money.Wide) money.Wide {
	switch {
	case a.AtLeast(tenThousand):
		return PercentWide(a, 4)
	case a.AtLeast(oneThousand):
		return PercentWide(a, 2.5)
	}
	return a
}

// Percent takes p percent off, rounded to a whole penny.
func Percent(a money.Amount, p float64) money.Amount {
	return round(PercentWide(money.WideOf(a), p))
}

// Volume gives 2.5 percent from 1,000 pounds and 4 percent from 10,000, rounded to a whole penny.
func Volume(a money.Amount) money.Amount {
	return round(VolumeWide(money.WideOf(a)))
}

// round keeps the amount in range of whole pence.
func round(w money.Wide) money.Amount {
	if a, ok := w.Amount(); ok {
		return a
	}
	switch {
	case w.IsNaN():
		return 0
	case w.Negative():
		return money.Amount(math.MinInt64)
	}
	return money.Amount(math.MaxInt64)
}
