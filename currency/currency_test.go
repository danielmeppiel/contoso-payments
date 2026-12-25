package currency

import (
	"testing"

	"harbour/exact"
	"harbour/money"
)

func TestFromPounds(t *testing.T) {
	for _, c := range []struct {
		pence money.Amount
		rate  string
		code  string
		want  string
	}{
		{10, "1.15", "EUR", "0.12"}, // 0.115
		{30, "1.15", "EUR", "0.34"}, // 0.345
		{100, "128.5", "JPY", "128"},
		{300, "128.5", "JPY", "386"}, // 385.5
		{1000000, "128.5", "JPY", "1,285,000"},
		{100, "128.50000000000000000001", "JPY", "129"},
	} {
		rate, err := exact.Parse(c.rate)
		if err != nil {
			t.Fatal(err)
		}
		if got := FromPounds(c.pence, rate, c.code); got != c.want {
			t.Errorf("%v at %s: %s", c.pence, c.rate, got)
		}
	}
}
