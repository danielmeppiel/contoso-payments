package ledger

import (
	"strings"
	"testing"

	"harbour/invoice"
	"harbour/refund"
)

func TestTakings(t *testing.T) {
	for gross, want := range map[string]string{
		"100,00": "83.33 16.67",
		"0,03":   "0.03 0.00", // a sixth is half a penny
		"0,09":   "0.07 0.02", // 1.5
		"-0,09":  "-0.07 -0.02",
		"-0,03":  "-0.03 0.00",
	} {
		rows, err := Read(strings.NewReader("K1;2011-05-03;;;;;" + gross))
		if err != nil {
			t.Fatal(err)
		}
		if got := rows[0].Net.String() + " " + rows[0].Tax.String(); got != want {
			t.Errorf("%s: %s", gross, got)
		}
	}
}

func TestAPennyOut(t *testing.T) {
	for gross, ok := range map[string]bool{"119,98": false, "119,99": true, "120,01": true, "120,02": false} {
		if _, err := Read(strings.NewReader("1;2011-05-03;;;100,00;20,00;" + gross)); (err == nil) != ok {
			t.Errorf("%s: %v", gross, err)
		}
	}
}

// Accounting has always got nothing as -0,00 in a credit note, and as 0,00 elsewhere.
func TestNothing(t *testing.T) {
	inv, err := invoice.Make(invoice.Order{
		Number: "7", Date: "2011-05-03", Collected: true,
		Items:    []invoice.Item{{Quantity: 1, Price: "0.05", Tax: "Z"}},
		Returned: []invoice.Return{{Line: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := Entry(inv) + Credit(inv, refund.For(inv))
	if got != "7;2011-05-03;;;0,05;0,00;0,05\nC7;2011-05-03;;;-0,05;-0,00;-0,05\n" {
		t.Error(got)
	}
}
