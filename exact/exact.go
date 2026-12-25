// Package exact has numbers that are not amounts of whole pence: quantities, prices,
// costs, percentages and rates. They count exactly as they are written, and so does
// everything that is worked out from them, until somebody rounds.
package exact

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// Number is an exact number. The zero value is 0. Numbers never change.
type Number struct {
	value *big.Rat // nil is 0
	minus bool     // written as "-0", which some forms print
}

// tiny is where a number is so close to nothing that only its sign counts: ten to the
// minus 1,100. A floating point number is 0 long before. Without this, a slip of the
// pen such as 1e-999999999 would keep the machine busy for days.
const tiny = 1100

// Of makes a number from a whole one.
func Of(n int64) Number { return Number{value: big.NewRat(n, 1)} }

// Ratio is a divided by b.
func Ratio(a, b int64) Number { return Number{value: big.NewRat(a, b)} }

// FromFloat takes a floating point number for the shortest decimal number that people
// would write for it: 0.145 is 145 thousandths. Infinity and "nan" give 0.
func FromFloat(f float64) Number {
	n, _ := Parse(strconv.FormatFloat(f, 'g', -1, 64))
	return n
}

// Parse reads what strconv.ParseFloat reads, except for infinity and "nan".
func Parse(s string) (Number, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f-f != 0 {
		return Number{}, fmt.Errorf("bad number %q", s)
	}
	t := strings.ToLower(strings.ReplaceAll(s, "_", ""))
	minus := strings.HasPrefix(t, "-")
	t = strings.TrimLeft(t, "+-")

	// The number is digits, times 10 or 2 to the power of exp.
	base, power, perDigit, mark := 10, int64(10), 1, "e"
	if strings.HasPrefix(t, "0x") {
		base, power, perDigit, mark, t = 16, 2, 4, "p", t[2:]
	}
	t, after, _ := strings.Cut(t, mark)
	exp := 0
	if after != "" {
		// What doesn't fit gives the largest or smallest int, which is as good.
		exp, _ = strconv.Atoi(after)
		exp = max(-1<<40, min(exp, 1<<40))
	}
	whole, part, _ := strings.Cut(t, ".")
	exp -= len(part) * perDigit
	digits, ok := new(big.Int).SetString(whole+part, base)
	if !ok {
		return Number{}, fmt.Errorf("bad number %q", s)
	}
	if digits.Sign() == 0 {
		return Number{minus: minus}, nil
	}
	size := exp + len(digits.Text(base))*perDigit
	if size > tiny {
		return Number{}, fmt.Errorf("bad number %q", s)
	}
	if size < -tiny {
		digits.SetInt64(1)
		exp = -tiny
	}
	if minus {
		digits.Neg(digits)
	}
	factor := new(big.Int).Exp(big.NewInt(power), big.NewInt(int64(max(exp, -exp))), nil)
	if exp < 0 {
		return Number{value: new(big.Rat).SetFrac(digits, factor)}, nil
	}
	return Number{value: new(big.Rat).SetInt(digits.Mul(digits, factor))}, nil
}

// UnmarshalJSON reads a number as it is written. Like any other field, null leaves it alone.
func (n *Number) UnmarshalJSON(text []byte) error {
	if string(text) == "null" {
		return nil
	}
	var number json.Number
	if text[0] == '"' {
		return fmt.Errorf("%s is no number", text)
	}
	if err := json.Unmarshal(text, &number); err != nil {
		return err
	}
	read, err := Parse(number.String())
	if err == nil {
		*n = read
	}
	return err
}

func (n Number) rat() *big.Rat {
	if n.value == nil {
		return new(big.Rat)
	}
	return n.value
}

// Plus is n + m.
func (n Number) Plus(m Number) Number { return Number{value: new(big.Rat).Add(n.rat(), m.rat())} }

// Minus is n - m.
func (n Number) Minus(m Number) Number { return Number{value: new(big.Rat).Sub(n.rat(), m.rat())} }

// Times is n * m.
func (n Number) Times(m Number) Number { return Number{value: new(big.Rat).Mul(n.rat(), m.rat())} }

// Over is n / m, which must not be 0.
func (n Number) Over(m Number) Number { return Number{value: new(big.Rat).Quo(n.rat(), m.rat())} }

// Percent is p percent of n.
func (n Number) Percent(p Number) Number { return n.Times(p).Over(Of(100)) }

// Cmp is negative if n is less than m, 0 if they are the same, and positive if n is more.
func (n Number) Cmp(m Number) int { return n.rat().Cmp(m.rat()) }

// Sign is -1, 0 or 1.
func (n Number) Sign() int { return n.rat().Sign() }

// Float is the nearest floating point number. It is for printing, and for the checks of
// what people type. Nothing may be worked out from it.
func (n Number) Float() float64 {
	f, _ := n.rat().Float64()
	if n.minus {
		return -f
	}
	return f
}

// Round gives n in units of a hundredth for 2 places, or in whole ones for 0. Exactly
// half a unit goes to the even one, up or down, so that nobody is favoured: finance
// wants it that way everywhere.
func (n Number) Round(places int) *big.Int {
	unit := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	r := new(big.Rat).Mul(n.rat(), new(big.Rat).SetInt(unit))
	units, rest := new(big.Int).QuoRem(new(big.Int).Abs(r.Num()), r.Denom(), new(big.Int))
	half := rest.Lsh(rest, 1).Cmp(r.Denom())
	if half > 0 || half == 0 && units.Bit(0) == 1 {
		units.Add(units, big.NewInt(1))
	}
	if r.Sign() < 0 {
		units.Neg(units)
	}
	return units
}
