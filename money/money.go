// Package money holds amounts in pounds. Written in 2011.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Amount is a sum of money in pounds.
type Amount float64

// Parse reads "1,234.56" or "-3.5".
func Parse(s string) (Amount, error) {
	f, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(s), ",", ""), 64)
	if err != nil {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	return Amount(f), nil
}

// Times multiplies an amount by a factor.
func (a Amount) Times(f float64) Amount { return Amount(float64(a) * f) }

// String prints pounds and pence with separators: 1,234.56.
func (a Amount) String() string {
	s := fmt.Sprintf("%.2f", float64(a))
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, pence := s[:len(s)-3], s[len(s)-3:]
	out := ""
	for len(whole) > 3 {
		out = "," + whole[len(whole)-3:] + out
		whole = whole[:len(whole)-3]
	}
	return sign + whole + out + pence
}
