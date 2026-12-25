package commission

import (
	"testing"

	"harbour/money"
)

func TestOn(t *testing.T) {
	for sales, want := range map[money.Amount]money.Amount{
		50: 2, 150: 4, -50: -2, -150: -4, // 1.5, 4.5
		500000:  15000,
		500001:  15000,
		500013:  15001, // 0.52
		2000010: 75000, // 0.5
		2000030: 75002, // 1.5
	} {
		if got := On(sales); got != want {
			t.Errorf("%v: %v", sales, got)
		}
	}
}
