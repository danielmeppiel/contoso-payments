package refund

import (
	"testing"

	"harbour/invoice"
)

func TestReturned(t *testing.T) {
	order := invoice.Order{Items: []invoice.Item{{Name: "Rope", Quantity: 1, Price: "10.00", Tax: "S"}}, Returned: []int{1, 7}}
	inv, err := invoice.Make(order)
	if err != nil {
		t.Fatal(err)
	}
	if lines, total := For(inv); len(lines) != 1 || total.String() != "-12.00" {
		t.Fatalf("%v %v", lines, total)
	}
}
