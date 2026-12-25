package ledger

import (
	"testing"

	"harbour/invoice"
)

func TestEntry(t *testing.T) {
	for want, o := range map[string]invoice.Order{
		"1041;108,62;17,43;126,05;-30,05\n": {Number: "1041", Returned: []int{2}, Items: []invoice.Item{
			{Name: "Rope", Quantity: 25, Price: "3.20", Tax: "S"},
			{Name: "Lamp oil", Quantity: 4, Price: "7.95", Tax: "R", Discount: 10},
		}},
		"7;-5,20;-0,01;-5,21;0,00\n": {Number: "7", Returned: []int{2}, Items: []invoice.Item{
			{Name: "Deposit back", Quantity: 1, Price: "-5", Tax: "Z"},
			{Name: "Sample", Quantity: 1, Price: "0", Tax: "S"},
			{Name: "Credit", Quantity: 2, Price: "-0.10", Tax: "R"},
		}},
		"9;12345,00;2469,00;14814,00;0,00\n": {Number: "9", Items: []invoice.Item{
			{Name: "Anchor", Quantity: 1, Price: "12,859.375", Tax: "S"},
		}},
		"10;NaN;NaN;NaN;NaN\n": {Number: "10", Returned: []int{2}, Items: []invoice.Item{
			{Name: "a", Quantity: 2, Price: "Inf", Tax: "S", Discount: -5},
			{Name: "b", Quantity: -1, Price: "-inf", Tax: "Z"},
		}},
		"11;NaN;NaN;NaN;0,00\n": {Number: "11", Items: []invoice.Item{
			{Name: "a", Quantity: 1e300, Price: "1e10", Tax: "S"},
		}},
		"12;-Inf;-Inf;-Inf;0,00\n": {Number: "12", Items: []invoice.Item{
			{Name: "a", Quantity: 1, Price: "1e10", Tax: "S", Discount: 1e308},
		}},
		"13;96000000000000000,00;19200000000000000,00;115200000000000000,00;-115200000000000000,00\n": {Number: "13", Returned: []int{1}, Items: []invoice.Item{
			{Name: "a", Quantity: 1, Price: "1e17", Tax: "S"},
		}},
	} {
		inv, err := invoice.Make(o)
		if err != nil {
			t.Fatal(err)
		}
		if got := Entry(inv); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
