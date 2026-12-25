// Package money holds amounts as whole pence. Written in 2011, moved to pence later.
package money

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
)

// Amount is a sum of money in whole pence.
type Amount int64

// decimal matches the plain decimal numbers that can be read exactly.
var decimal = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE]([+-]?[0-9]+))?$`)

// exact turns a number that strconv.ParseFloat read as f into exact pounds. Plain
// decimals are taken as written; anything else, such as hexadecimal, as f. So are
// numbers too small for floating point to hold exactly, which it read as f too.
func exact(t string, f float64) *big.Rat {
	if math.Abs(f) < 0x1p-1022 {
		return new(big.Rat).SetFloat64(f)
	}
	if m := decimal.FindStringSubmatch(t); m != nil {
		// Huge exponents only reach here when the value underflows; f already holds it.
		if e, err := strconv.Atoi(m[3]); m[3] == "" || (err == nil && e > -1000 && e < 1000) {
			if r, ok := new(big.Rat).SetString(t); ok {
				return r
			}
		}
	}
	return new(big.Rat).SetFloat64(f)
}

// Parse reads "1,234.56" or "-3.5". Fractions of a penny are rounded. Infinities, NaN
// and amounts too large for whole pence are refused; ParseWide takes them.
func Parse(s string) (Amount, error) {
	w, err := ParseWide(s)
	if err != nil {
		return 0, err
	}
	a, ok := w.Amount()
	if !ok {
		return 0, fmt.Errorf("bad amount %q: out of range", s)
	}
	return a, nil
}

// Decimal turns a factor such as a quantity or a percentage into an exact number,
// taking it as the shortest decimal that it was written as.
func Decimal(f float64) *big.Rat {
	r, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
	if !ok {
		r = new(big.Rat).SetFloat64(f)
	}
	return r
}

var hundred = big.NewInt(100)

// pence rounds an exact number of pounds to whole pence.
// Exactly half a penny goes to the even penny, as finance decided:
// 1.005 becomes 1.00, 1.015 becomes 1.02 and -1.005 becomes -1.00.
func pence(pounds *big.Rat) *big.Int {
	num := new(big.Int).Mul(pounds.Num(), hundred)
	den := pounds.Denom()
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() != 0 {
		twice := new(big.Int).Lsh(new(big.Int).Abs(r), 1)
		if c := twice.Cmp(den); c > 0 || (c == 0 && q.Bit(0) == 1) {
			q.Add(q, big.NewInt(int64(num.Sign())))
		}
	}
	return q
}

// Round turns an exact number of pounds into whole pence, exactly half a penny to the even penny.
func Round(pounds *big.Rat) (Amount, error) {
	a, ok := Wide{pounds: pounds}.Amount()
	if !ok {
		return 0, fmt.Errorf("amount out of range")
	}
	return a, nil
}

// Pounds returns the amount as an exact number of pounds.
func (a Amount) Pounds() *big.Rat { return big.NewRat(int64(a), 100) }

// String prints pounds and pence with separators: 1,234.56.
func (a Amount) String() string { return WideOf(a).String() }
