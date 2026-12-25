package refund

import (
	"testing"

	"harbour/invoice"
)

func TestReturned(t *testing.T) {
	order := invoice.Order{
		Date:     "2011-05-03",
		Items:    []invoice.Item{{Name: "Rope", Quantity: 4, Price: "10.00", Tax: "S"}},
		Returned: []invoice.Return{{Line: 1, Quantity: 1}, {Line: 7}},
	}
	inv, err := invoice.Make(order)
	if err != nil {
		t.Fatal(err)
	}
	if note := For(inv); len(note.Lines) != 1 || note.Gross.String() != "12.00" {
		t.Fatalf("%+v", note)
	}
}
