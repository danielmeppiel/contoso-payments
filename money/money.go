// Package money holds amounts in whole pence.
//
// 2011-02  first version
// 2012-09  brackets for a minus, as the bookkeepers write it
// 2014-01  AtLeast and Zero, after the business with the free carriage
//
// Since then, amounts have become whole pence, and AtLeast and Zero are gone: pence can
// be compared as they are. Prices and costs may have parts of a penny. They are exact
// numbers of pounds, and Round makes an amount of what was worked out from them.
package money

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"harbour/exact"
)

// Amount is a sum of money in pence.
type Amount int64

// Pound is a hundred pence.
const Pound Amount = 100

// most is more than anybody pays Harbour Supplies at once, in pounds. Anything above is
// a typing error.
const most = 1e7

// Parse reads "1,234.56", "-3.5", "£12" or "(12.50)", which is minus 12.50. Parts of a
// penny are rounded.
func Parse(s string) (Amount, error) {
	n, err := ParsePrice(s)
	return Round(n), err
}

// ParsePrice reads the same as Parse, but keeps parts of a penny.
func ParsePrice(s string) (exact.Number, error) {
	t := strings.TrimSpace(s)
	minus := false
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		minus, t = true, t[1:len(t)-1]
	}
	t = strings.NewReplacer(",", "", "£", "").Replace(t)
	n, err := exact.Parse(t)
	if err != nil || !Sane(n) {
		return exact.Number{}, fmt.Errorf("bad amount %q", s)
	}
	if minus {
		n = exact.Number{}.Minus(n)
	}
	return n, nil
}

// Sane is false for a number of pounds that can only be a mistake. It looks at what was
// written, before any rounding.
func Sane(pounds exact.Number) bool { return math.Abs(pounds.Float()) <= most }

// Sane is false for amounts that can only be a mistake.
func (a Amount) Sane() bool { return -most*Pound <= a && a <= most*Pound }

// UnmarshalJSON reads a number of pounds, and rounds parts of a penny. A number that
// isn't sane gives an amount that isn't sane either, whatever the rounding does to it.
func (a *Amount) UnmarshalJSON(text []byte) error {
	n := a.Exact()
	if err := n.UnmarshalJSON(text); err != nil {
		return err
	}
	switch {
	case Sane(n):
		*a = Round(n)
	case string(text) != "null":
		*a = most*Pound + 1
	}
	return nil
}

// Round makes whole pence of a number of pounds.
func Round(pounds exact.Number) Amount { return Amount(pounds.Round(2).Int64()) }

// Exact is the amount as a number of pounds, for working out something from it.
func (a Amount) Exact() exact.Number { return exact.Ratio(int64(a), int64(Pound)) }

// String prints pounds and pence with separators: 1,234.56.
func (a Amount) String() string { return Hundredths(big.NewInt(int64(a))) }

// Hundredths prints a number of hundredths with separators, for pounds or foreign money.
func Hundredths(n *big.Int) string {
	s := fmt.Sprintf("%03d", new(big.Int).Abs(n))
	if n.Sign() < 0 {
		s = "-" + s
	}
	return Group(s[:len(s)-2]) + "." + s[len(s)-2:]
}

// Group puts the separators into a whole number.
func Group(whole string) string {
	sign := ""
	if strings.HasPrefix(whole, "-") {
		sign, whole = "-", whole[1:]
	}
	out := ""
	for len(whole) > 3 {
		out = "," + whole[len(whole)-3:] + out
		whole = whole[:len(whole)-3]
	}
	return sign + whole + out
}
