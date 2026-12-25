package invoice

import "testing"

func TestTotals(t *testing.T) {
	inv, err := Make(Order{Items: []Item{{Name: "Rope", Quantity: 3, Price: "10.00", Tax: "S"}}})
	if err != nil || inv.Net.String() != "30.00" || inv.Gross.String() != "36.00" {
		t.Fatalf("%+v %v", inv, err)
	}
}
