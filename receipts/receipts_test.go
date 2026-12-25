package receipts

import (
	"strings"
	"testing"

	"harbour/bank"
	"harbour/money"
)

func TestSmallDifferences(t *testing.T) {
	for pence, want := range map[money.Amount]string{
		10005: "WRITTEN OFF", 9995: "WRITTEN OFF", 10006: "ON ACCOUNT M", 9994: "PART PAID",
	} {
		b, err := ReadOpen([]string{"7;M;2011-05-03;100.005"})
		if err != nil {
			t.Fatal(err)
		}
		b.Take(bank.Payment{Amount: pence, Text: "INV 7"})
		if log := b.log.String(); !strings.Contains(log, want) {
			t.Errorf("%v: %s", pence, log)
		}
	}
}
