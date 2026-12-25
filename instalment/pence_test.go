package instalment

import (
	"testing"
	"time"

	"harbour/exact"
	"harbour/money"
)

func TestAddsUp(t *testing.T) {
	for _, c := range []struct {
		text                      string
		months                    int
		charge, total, each, last money.Amount
	}{
		{"100", 3, 0, 10000, 3333, 3334},
		{"200", 3, 0, 20000, 6666, 6668},
		{"100.20", 7, 250, 10270, 1467, 1468}, // the charge is 2.505
		{"100.60", 7, 252, 10312, 1473, 1474}, // 2.515
		{"30.004", 3, 0, 3000, 1000, 1000},
		{"29.999999", 3, 0, 3000, 1000, 1000},
		{"30.005", 1, 0, 3000, 3000, 3000},
	} {
		n, err := exact.Parse(c.text)
		if err != nil {
			t.Fatal(err)
		}
		p, err := MakeExact(n, c.months, time.Time{})
		if err != nil || p.Charge != c.charge || p.Total != c.total {
			t.Fatalf("%s: %+v %v", c.text, p, err)
		}
		left := p.Total
		for i, part := range p.Parts {
			want := c.each
			if i == c.months-1 {
				want = c.last
			}
			left -= part.Amount
			if part.Amount != want || part.Left != left {
				t.Errorf("%s, part %d: %v, %v left", c.text, i+1, part.Amount, part.Left)
			}
		}
		if left != 0 {
			t.Errorf("%s: %v is left", c.text, left)
		}
	}
}

// Rounding up doesn't lift anybody over a limit.
func TestRefuses(t *testing.T) {
	for text, months := range map[string]int{"29.996": 3, "68.29": 7, "10000000.004": 6, "0": 1, "-50": 1} {
		n, err := exact.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if p, err := MakeExact(n, months, time.Time{}); err == nil {
			t.Errorf("%s in %d months: %+v", text, months, p)
		}
	}
}
