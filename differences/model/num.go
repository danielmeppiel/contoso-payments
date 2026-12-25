package main

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// legacy switches the model to what the ORIGINAL does: nothing is rounded before it is
// printed, and limits have the original's slack. It only serves to validate the model
// against the original binaries (flag -legacy). The rules are the other branch.
var legacy bool

type rat = *big.Rat

var errBad = errors.New("refused")

func q(s string) rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("constant " + s)
	}
	return r
}

var zero, one, cent, hundred, half = q("0"), q("1"), q("0.01"), q("100"), q("0.5")

func add(a, b rat) rat        { return new(big.Rat).Add(a, b) }
func sub(a, b rat) rat        { return new(big.Rat).Sub(a, b) }
func mul(a, b rat) rat        { return new(big.Rat).Mul(a, b) }
func quo(a, b rat) rat        { return new(big.Rat).Quo(a, b) }
func neg(a rat) rat           { return new(big.Rat).Neg(a) }
func whole(n int) rat         { return new(big.Rat).SetInt64(int64(n)) }
func less(a, b rat) bool      { return a.Cmp(b) < 0 }
func nothing(a rat) bool      { return new(big.Rat).Abs(a).Cmp(q("0.005")) < 0 }
func percentOff(a, p rat) rat { return sub(a, quo(mul(a, p), hundred)) }

func reached(a, limit rat) bool {
	if legacy {
		return a.Cmp(sub(limit, q("0.000001"))) > 0
	}
	return a.Cmp(limit) >= 0
}

func floorInt(a rat) *big.Int {
	return new(big.Int).Div(a.Num(), a.Denom()) // Euclidean, and Denom > 0: this is the floor
}

// nearest rounds to a whole number, exactly half to the even neighbour.
func nearest(a rat) *big.Int {
	n := floorInt(a)
	rest := sub(a, new(big.Rat).SetInt(n))
	if c := rest.Cmp(half); c > 0 || c == 0 && n.Bit(0) == 1 {
		n.Add(n, big.NewInt(1))
	}
	return n
}

// roundTo goes to the nearest multiple of unit. Every rounding of the rules is a call of it.
func roundTo(a, unit rat) rat {
	if legacy {
		return a
	}
	return mul(new(big.Rat).SetInt(nearest(quo(a, unit))), unit)
}

func pennies(a rat) rat { return roundTo(a, cent) }

func cutPennies(a rat) rat {
	if legacy {
		return a
	}
	return mul(new(big.Rat).SetInt(floorInt(quo(a, cent))), cent)
}

func decimals(a rat, digits int) string {
	if legacy {
		f, _ := a.Float64()
		return strconv.FormatFloat(f, 'f', digits, 64)
	}
	scaled := a
	for i := 0; i < digits; i++ {
		scaled = mul(scaled, whole(10))
	}
	if !scaled.IsInt() {
		panic("oracle bug: printing an amount that was not rounded: " + a.RatString())
	}
	return a.FloatString(digits)
}

func separators(s string) string {
	minus := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	end := strings.IndexByte(s, '.')
	if end < 0 {
		end = len(s)
	}
	for i := end - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if minus {
		return "-" + s
	}
	return s
}

func show(a rat) string {
	s := decimals(a, 2)
	if s == "-0.00" {
		s = "0.00"
	}
	return separators(s)
}

// Num is a number of an input: exactly as written, and as the original sees it. A number
// too small for the original (1e-400) is nothing.
type Num struct {
	r rat
	f float64
}

func (n Num) val() rat {
	if n.r == nil {
		return zero
	}
	return n.r
}

func number(s string) (Num, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return Num{}, errBad
	}
	if f == 0 {
		return Num{r: zero, f: f}, nil
	}
	r, ok := new(big.Rat).SetString(strings.ReplaceAll(s, "_", ""))
	if !ok {
		panic("oracle: can't read " + s)
	}
	if g, _ := r.Float64(); g != f {
		panic(fmt.Sprintf("oracle: %s read as %v, not %v", s, g, f))
	}
	return Num{r, f}, nil
}

// UnmarshalJSON sees the digits as they were sent. null leaves the number alone.
func (n *Num) UnmarshalJSON(raw []byte) error {
	if string(raw) == "null" {
		return nil
	}
	v, err := number(string(raw))
	if err == nil {
		*n = v
	}
	return err
}

func (n Num) sane() bool { return math.Abs(n.f) <= 1e7 }

// moneyText reads what people write for an amount. It does not round.
func moneyText(s string) (Num, error) {
	t := strings.TrimSpace(s)
	minus := strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")")
	if minus {
		t = t[1 : len(t)-1]
	}
	n, err := number(strings.ReplaceAll(strings.ReplaceAll(t, ",", ""), "£", ""))
	if err != nil || !n.sane() {
		return Num{}, errBad
	}
	if minus {
		n = Num{neg(n.r), -n.f}
	}
	return n, nil
}
