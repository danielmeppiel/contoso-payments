package refund

import (
	"testing"

	"harbour/invoice"
	"harbour/money"
)

func TestShares(t *testing.T) {
	for _, c := range []struct {
		price    string
		of, back float64
		net, tax money.Amount
	}{
		{"0.25", 2, 1, 25, 5},
		{"0.125", 2, 1, 12, 2},      // half of 0.25; tax on 0.12 is 0.024
		{"0.135", 2, 1, 14, 3},      // half of 0.27
		{"3.335", 3, 1, 333, 67},    // a third of 10.00, not 3.335
		{"0.333", 10, 3.5, 117, 23}, // 3.33 * 0.35 = 1.1655
		{"1.00", 2, 9, 200, 40},
		{"1.00", 2, 0, 200, 40},
	} {
		inv, err := invoice.Make(invoice.Order{
			Date:     "2011-05-03",
			Items:    []invoice.Item{{Quantity: c.of, Price: c.price, Tax: "S"}},
			Returned: []invoice.Return{{Line: 1, Quantity: c.back}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if n := For(inv); n.Net != c.net || n.Tax != c.tax || n.Gross != c.net+c.tax {
			t.Errorf("%v of %v at %s: %v %v %v", c.back, c.of, c.price, n.Net, n.Tax, n.Gross)
		}
	}
}
