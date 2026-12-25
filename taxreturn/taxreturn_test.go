package taxreturn

import (
	"testing"

	"harbour/money"
)

func TestPounds(t *testing.T) {
	for a, want := range map[money.Amount]string{
		120000: "1200.00", 119999: "1199.00", 99: "0.00", 0: "0.00", -1: "-1.00", -100: "-1.00", -101: "-2.00",
	} {
		if got := pounds(a); got != want {
			t.Errorf("%v: %s", a, got)
		}
	}
}
