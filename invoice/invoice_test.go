package invoice

import "testing"

func TestTotals(t *testing.T) {
	inv, err := Make(Order{Date: "2011-05-03", Items: []Item{{Name: "Rope", Quantity: 30, Price: "10.00", Tax: "S"}}})
	if err != nil || inv.Net.String() != "300.00" || inv.Gross.String() != "360.00" {
		t.Fatalf("%+v %v", inv, err)
	}
}

func TestCarriage(t *testing.T) {
	inv, err := Make(Order{Date: "2011-05-03", Items: []Item{{Name: "Rope", Quantity: 1, Price: "10.00", Tax: "S"}}})
	if err != nil || inv.Net.String() != "14.95" || inv.Gross.String() != "17.94" {
		t.Fatalf("%+v %v", inv, err)
	}
}
