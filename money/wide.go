package money

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Wide is an amount on its way to whole pence, worked out exactly. Besides ordinary
// numbers it keeps what the 2011 program could reach with floating point pounds and
// still printed: amounts too large for an Amount, infinities, NaN and a zero with a
// minus sign. It follows the sign rules of floating point, so that statements and
// the ledger print what they always have.
type Wide struct {
	odd     string   // "", "NaN", "+Inf" or "-Inf"
	pounds  *big.Rat // the exact number of pounds when odd is ""
	negZero bool     // a zero worked out from negative numbers, printed -0.00
}

var (
	nan      = Wide{odd: "NaN"}
	plusInf  = Wide{odd: "+Inf"}
	minusInf = Wide{odd: "-Inf"}
	// Floating point pounds became infinite from 2^1024 - 2^970 on.
	overflow = new(big.Rat).SetInt(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 1024), new(big.Int).Lsh(big.NewInt(1), 970)))
)

// WideOf widens an amount.
func WideOf(a Amount) Wide { return Wide{pounds: a.Pounds()} }

// ParseWide reads "1,234.56" or "-3.5" exactly, and also "NaN" and "Inf" as the 2011 program did.
func ParseWide(s string) (Wide, error) {
	t := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	f, err := strconv.ParseFloat(t, 64)
	switch {
	case err != nil:
		return Wide{}, fmt.Errorf("bad amount %q", s)
	case math.IsNaN(f):
		return nan, nil
	case math.IsInf(f, 1):
		return plusInf, nil
	case math.IsInf(f, -1):
		return minusInf, nil
	}
	if f == 0 {
		return Wide{negZero: math.Signbit(f)}, nil
	}
	return Wide{pounds: exact(t, f)}, nil
}

// Factor turns a factor such as a quantity or a percentage into an exact number,
// taking it as the shortest decimal that it was written as.
func Factor(f float64) Wide {
	if f == 0 {
		return Wide{negZero: math.Signbit(f)}
	}
	return Wide{pounds: Decimal(f)}
}

// Ratio turns an exact fraction into a factor.
func Ratio(r *big.Rat) Wide { return Wide{pounds: r} }

func (w Wide) rat() *big.Rat {
	if w.pounds == nil {
		return new(big.Rat)
	}
	return w.pounds
}

func (w Wide) infinite() int {
	switch w.odd {
	case "+Inf":
		return 1
	case "-Inf":
		return -1
	}
	return 0
}

// finite becomes infinite where floating point pounds did. A zero takes the sign given.
func finite(r *big.Rat, negZero bool) Wide {
	if new(big.Rat).Abs(r).Cmp(overflow) >= 0 {
		if r.Sign() < 0 {
			return minusInf
		}
		return plusInf
	}
	return Wide{pounds: r, negZero: negZero && r.Sign() == 0}
}

// Signbit tells whether w has a minus sign: below zero, -Inf, or a negative zero.
func (w Wide) Signbit() bool { return w.Negative() || (w.IsZero() && w.negZero) }

// IsNaN tells whether w is not a number.
func (w Wide) IsNaN() bool { return w.odd == "NaN" }

// Add adds two amounts.
func (w Wide) Add(v Wide) Wide {
	switch {
	case w.IsNaN() || v.IsNaN():
		return nan
	case w.infinite()*v.infinite() < 0:
		return nan
	case w.odd != "":
		return w
	case v.odd != "":
		return v
	}
	return finite(new(big.Rat).Add(w.rat(), v.rat()), w.Signbit() && v.Signbit())
}

// Neg changes the sign.
func (w Wide) Neg() Wide {
	switch w.odd {
	case "+Inf":
		return minusInf
	case "-Inf":
		return plusInf
	case "NaN":
		return nan
	}
	return Wide{pounds: new(big.Rat).Neg(w.rat()), negZero: !w.Signbit()}
}

// Times multiplies two amounts, or an amount by a factor.
func (w Wide) Times(v Wide) Wide {
	switch {
	case w.IsNaN() || v.IsNaN():
		return nan
	case (w.odd != "" && v.IsZero()) || (v.odd != "" && w.IsZero()):
		return nan
	case w.odd != "" || v.odd != "":
		if w.Signbit() != v.Signbit() {
			return minusInf
		}
		return plusInf
	}
	return finite(new(big.Rat).Mul(w.rat(), v.rat()), w.Signbit() != v.Signbit())
}

// Negative tells whether w is below zero. NaN is not.
func (w Wide) Negative() bool { return w.odd == "-Inf" || (w.odd == "" && w.rat().Sign() < 0) }

// IsZero tells whether w is zero.
func (w Wide) IsZero() bool { return w.odd == "" && w.rat().Sign() == 0 }

// AtLeast tells whether w is at least x pounds. NaN is not.
func (w Wide) AtLeast(x *big.Rat) bool {
	return w.odd == "+Inf" || (w.odd == "" && w.rat().Cmp(x) >= 0)
}

// Round rounds to a whole penny, exactly half a penny to the even penny.
func (w Wide) Round() Wide {
	if w.odd != "" {
		return w
	}
	return finite(new(big.Rat).SetFrac(pence(w.rat()), hundred), w.Signbit())
}

// Amount returns w as whole pence, if it is a number that fits. A zero with a minus
// sign fits as 0 but loses its sign; Exact tells whether nothing is lost.
func (w Wide) Amount() (Amount, bool) {
	if w.odd != "" {
		return 0, false
	}
	p := pence(w.rat())
	if !p.IsInt64() {
		return 0, false
	}
	return Amount(p.Int64()), true
}

// Exact tells whether w fits in an Amount as it is: a number of whole pence in range,
// and not a zero with a minus sign.
func (w Wide) Exact() bool {
	_, ok := w.Amount()
	return ok && new(big.Rat).Mul(w.rat(), new(big.Rat).SetInt(hundred)).IsInt() && !(w.IsZero() && w.negZero)
}

// digits splits w, rounded to whole pence, into its sign, pounds and pence, or returns
// what the 2011 program printed for infinities and NaN.
func (w Wide) digits() (odd string, negative bool, pounds string, p string) {
	if w.odd != "" {
		return w.odd, false, "", ""
	}
	n := pence(w.rat())
	negative = n.Sign() < 0 || (n.Sign() == 0 && w.Signbit())
	q, r := new(big.Int).QuoRem(new(big.Int).Abs(n), hundred, new(big.Int))
	return "", negative, q.String(), fmt.Sprintf("%02d", r.Int64())
}

// String prints pounds and pence with separators, 1,234.56, or NaN, +Inf and -Inf.
func (w Wide) String() string {
	odd, negative, whole, p := w.digits()
	if odd != "" {
		return odd
	}
	return sign(negative) + group(whole) + "." + p
}

// Plain prints pounds and pence without separators and with a decimal comma, 1234,56,
// or NaN, +Inf and -Inf.
func (w Wide) Plain() string {
	odd, negative, whole, p := w.digits()
	if odd != "" {
		return odd
	}
	return sign(negative) + whole + "," + p
}

func sign(negative bool) string {
	if negative {
		return "-"
	}
	return ""
}

func group(whole string) string {
	out := ""
	for len(whole) > 3 {
		out = "," + whole[len(whole)-3:] + out
		whole = whole[:len(whole)-3]
	}
	return whole + out
}
