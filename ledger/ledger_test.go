package ledger

import (
	"strings"
	"testing"

	"harbour/invoice"
)

func TestThereAndBack(t *testing.T) {
	inv, err := invoice.Make(invoice.Order{
		Number: "1041", Date: "2011-05-03", Account: "M12",
		Items: []invoice.Item{{Name: "Rope", Quantity: 500, Price: "3.20", Tax: "Z"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	text := Entry(inv)
	if text != "1041;2011-05-03;M12;;1560,00;0,00;1560,00\n" {
		t.Error(text)
	}
	rows, err := Read(strings.NewReader(text + "\n"))
	if err != nil || len(rows) != 1 || rows[0].Gross.String() != "1,560.00" {
		t.Errorf("%v %v", rows, err)
	}
}
