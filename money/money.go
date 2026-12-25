// Package money holds amounts as whole pence. Written in 2011, moved to pence later.
package money

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

// Amount is a sum of money in whole pence.
type Amount int64

// decimal matches the plain decimal numbers that can be read exactly.
var decimal = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE]([+-]?[0-9]+))?$`)

// Exact reads "1,234.56" or "-3.5" as an exact number of pounds.
// It accepts what the old floating point reader accepted, except infinities and NaN.
func Exact(s string) (*big.Rat, error) {
	t := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return nil, fmt.Errorf("bad amount %q", s)
	}
	if m := decimal.FindStringSubmatch(t); m != nil {
		// Huge exponents only reach here when the value underflows; f already holds it.
		if e, err := strconv.Atoi(m[3]); m[3] == "" || (err == nil && e > -1000 && e < 1000) {
			if r, ok := new(big.Rat).SetString(t); ok {
				return r, nil
			}
		}
	}
	return new(big.Rat).SetFloat64(f), nil
}

// Parse reads "1,234.56" or "-3.5". Fractions of a penny are rounded.
func Parse(s string) (Amount, error) {
	r, err := Exact(s)
	if err != nil {
		return 0, err
	}
	a, err := Round(r)
	if err != nil {
		return 0, fmt.Errorf("bad amount %q: %v", s, err)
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

var (
	hundred  = big.NewInt(100)
	minPence = big.NewInt(math.MinInt64)
	maxPence = big.NewInt(math.MaxInt64)
)

// Round turns an exact number of pounds into whole pence.
// Exactly half a penny goes to the even penny, as finance decided:
// 1.005 becomes 1.00, 1.015 becomes 1.02 and -1.005 becomes -1.00.
func Round(pounds *big.Rat) (Amount, error) {
	num := new(big.Int).Mul(pounds.Num(), hundred)
	den := pounds.Denom()
	q, r := new(big.Int).QuoRem(num, den, new(big.Int))
	if r.Sign() != 0 {
		twice := new(big.Int).Lsh(new(big.Int).Abs(r), 1)
		if c := twice.Cmp(den); c > 0 || (c == 0 && q.Bit(0) == 1) {
			q.Add(q, big.NewInt(int64(num.Sign())))
		}
	}
	if q.Cmp(minPence) < 0 || q.Cmp(maxPence) > 0 {
		return 0, fmt.Errorf("amount out of range")
	}
	return Amount(q.Int64()), nil
}

// Pounds returns the amount as an exact number of pounds.
func (a Amount) Pounds() *big.Rat { return big.NewRat(int64(a), 100) }

// Parts splits an amount into its sign, whole pounds and pence.
func (a Amount) Parts() (negative bool, pounds uint64, pence uint64) {
	n := uint64(a)
	if a < 0 {
		negative, n = true, -n
	}
	return negative, n / 100, n % 100
}

// String prints pounds and pence with separators: 1,234.56.
func (a Amount) String() string {
	negative, pounds, pence := a.Parts()
	whole := strconv.FormatUint(pounds, 10)
	out := ""
	for len(whole) > 3 {
		out = "," + whole[len(whole)-3:] + out
		whole = whole[:len(whole)-3]
	}
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%s%s.%02d", sign, whole, out, pence)
}
