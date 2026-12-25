// Package money holds amounts in pounds.
//
// 2011-02  first version
// 2012-09  brackets for a minus, as the bookkeepers write it
// 2014-01  AtLeast and Zero, after the business with the free carriage
package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Amount is a sum of money in pounds.
type Amount float64

// hair is what a sum may miss by, because 0.1 + 0.2 is not quite 0.3 in here.
const hair = 0.000001

// most is more than anybody pays Harbour Supplies at once. Anything above is a typing error.
const most = 1e7

// Parse reads "1,234.56", "-3.5", "£12" or "(12.50)", which is minus 12.50.
func Parse(s string) (Amount, error) {
	t := strings.TrimSpace(s)
	minus := false
	if strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		minus, t = true, t[1:len(t)-1]
	}
	t = strings.NewReplacer(",", "", "£", "").Replace(t)
	f, err := strconv.ParseFloat(t, 64)
	if err != nil || !Amount(f).Sane() {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	if minus {
		f = -f
	}
	return Amount(f), nil
}

// Sane is false for amounts that can only be a mistake.
func (a Amount) Sane() bool { return math.Abs(float64(a)) <= most }

// Times multiplies an amount by a factor.
func (a Amount) Times(f float64) Amount { return Amount(float64(a) * f) }

// Share is the part of an amount that belongs to part of a whole.
func (a Amount) Share(part, whole float64) Amount { return Amount(float64(a) * part / whole) }

// AtLeast tells whether an amount has reached a limit.
func (a Amount) AtLeast(limit Amount) bool { return a > limit-hair }

// Zero tells whether nothing is left that could be printed.
func (a Amount) Zero() bool { return math.Abs(float64(a)) < 0.005 }

// String prints pounds and pence with separators: 1,234.56.
func (a Amount) String() string {
	s := fmt.Sprintf("%.2f", float64(a))
	if s == "-0.00" { // customers rang up about this one
		s = "0.00"
	}
	return Group(s[:len(s)-3]) + s[len(s)-3:]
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
