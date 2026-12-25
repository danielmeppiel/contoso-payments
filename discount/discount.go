// Package discount applies what sales agreed with a customer.
package discount

import (
	"math"
	"math/big"

	"harbour/money"
)

var (
	oneHundred  = big.NewRat(100, 1)
	oneThousand = big.NewRat(1000, 1)
	tenThousand = big.NewRat(10000, 1)
)

// PercentExact takes p percent off an exact number of pounds, without rounding.
func PercentExact(pounds *big.Rat, p float64) *big.Rat {
	off := new(big.Rat).Mul(pounds, new(big.Rat).Quo(money.Decimal(p), oneHundred))
	return off.Sub(pounds, off)
}

// VolumeExact gives 2.5 percent from 1,000 pounds and 4 percent from 10,000,
// on an exact number of pounds, without rounding.
func VolumeExact(pounds *big.Rat) *big.Rat {
	switch {
	case pounds.Cmp(tenThousand) >= 0:
		return PercentExact(pounds, 4)
	case pounds.Cmp(oneThousand) >= 0:
		return PercentExact(pounds, 2.5)
	}
	return new(big.Rat).Set(pounds)
}

// Percent takes p percent off, rounded to a whole penny.
func Percent(a money.Amount, p float64) money.Amount {
	return round(PercentExact(a.Pounds(), p))
}

// Volume gives 2.5 percent from 1,000 pounds and 4 percent from 10,000, rounded to a whole penny.
func Volume(a money.Amount) money.Amount {
	return round(VolumeExact(a.Pounds()))
}

// round keeps the amount in range: a discount below 100 percent only makes it smaller.
func round(pounds *big.Rat) money.Amount {
	a, err := money.Round(pounds)
	if err != nil {
		if pounds.Sign() < 0 {
			return money.Amount(math.MinInt64)
		}
		return money.Amount(math.MaxInt64)
	}
	return a
}
