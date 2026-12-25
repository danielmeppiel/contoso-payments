package invoice

import (
	"encoding/json"
	"testing"

	"harbour/exact"
	"harbour/money"
)

func TestLines(t *testing.T) {
	for _, c := range []struct {
		order    string // items and more, for the 3rd of May 2011
		net, tax money.Amount
	}{
		{`"items": [{"quantity": 0.145, "price": "100", "tax": "Z"}]`, 1450, 0},
		{`"items": [{"quantity": 1, "price": "0.125", "tax": "Z"}]`, 12, 0},
		{`"items": [{"quantity": 1, "price": "0.135", "tax": "Z"}]`, 14, 0},
		{`"items": [{"quantity": -1, "price": "0.125", "tax": "Z"}]`, -12, 0},
		{`"items": [{"quantity": 0.12500000000000000000001, "price": "1", "tax": "Z"}]`, 13, 0},
		{`"items": [{"quantity": 1, "price": "0.50", "tax": "R"}]`, 50, 2},
		{`"items": [{"quantity": 1, "price": "0.70", "tax": "R"}]`, 70, 4},
		// Tax counts from the rounded net amount: 0.025 would be 0.02, not 0.03.
		{`"items": [{"quantity": 1, "price": "0.504", "tax": "R"}]`, 50, 2},
		{`"items": [{"quantity": 10, "price": "1.00", "tax": "Z", "discount": 7.25}], "class": "C"`, 904, 0},
		// Volume looks at the amount before rounding.
		{`"items": [{"quantity": 1, "price": "999.999", "tax": "Z"}]`, 100000, 0},
		{`"items": [{"quantity": 1, "price": "1000", "tax": "Z"}]`, 97500, 0},
		{`"items": [{"quantity": 1, "price": "10000", "tax": "Z"}]`, 960000, 0},
		{`"items": [{"code": "COAL", "quantity": 249.99999999999999999}]`, 9625, 481},
		{`"items": [{"code": "COAL", "quantity": 250}]`, 9062, 453},
	} {
		var o Order
		if err := json.Unmarshal([]byte(`{"date": "2011-05-03", "collected": true, `+c.order+`}`), &o); err != nil {
			t.Fatal(err)
		}
		inv, err := Make(o)
		if err != nil || inv.Net != c.net || inv.Tax != c.tax || inv.Gross != c.net+c.tax {
			t.Errorf("%s: %v %v %v", c.order, inv.Net, inv.Tax, err)
		}
	}
}

func TestFreeCarriage(t *testing.T) {
	for price, want := range map[string]money.Amount{
		"0.005": 0, "0.006": 495, "24.99": 495, "24.996": 0, "25": 0, // two lines each
	} {
		item := Item{Quantity: 1, Price: price, Tax: "Z"}
		inv, err := Make(Order{Date: "2011-05-03", Items: []Item{item, item}})
		if err != nil || inv.Carriage != want {
			t.Errorf("twice %s: carriage %v, %v", price, inv.Carriage, err)
		}
	}
	inv, err := Make(Order{Date: "2010-05-03", Items: []Item{{Quantity: 1, Price: "1", Tax: "Z"}}})
	if err != nil || inv.CarriageTax != 87 {
		t.Errorf("tax on carriage %v, %v", inv.CarriageTax, err)
	}
}

func TestReadItem(t *testing.T) {
	var items []Item
	text := `[{"QUANTITY": 3, "quantity": null, "code": "OIL"}, null, {"quantity": 0.1}]`
	if err := json.Unmarshal([]byte(text), &items); err != nil {
		t.Fatal(err)
	}
	for i, want := range []exact.Number{exact.Of(3), exact.Of(0), exact.Ratio(1, 10)} {
		if items[i].Exact().Cmp(want) != 0 || items[i].Quantity != want.Float() {
			t.Errorf("item %d: %v", i, items[i].Quantity)
		}
	}
	for _, text := range []string{`{"quantity": "3"}`, `{"code": 3}`, `[]`, `{"quantity": 1e400}`} {
		if err := json.Unmarshal([]byte(text), new(Item)); err == nil {
			t.Errorf("%s is an item", text)
		}
	}
}

func TestRefuses(t *testing.T) {
	for _, item := range []Item{
		{Quantity: 1, Price: "-0.001"},
		{Quantity: 1, Price: "10000000.004"},
		{Quantity: 100000, Price: "1"},
		{Quantity: 1, Price: "1", Discount: exact.Ratio(1001, 10)},
		{Quantity: 1, Code: "ANVIL"},
	} {
		if inv, err := Make(Order{Date: "2011-05-03", Items: []Item{item}}); err == nil {
			t.Errorf("%+v gives %v", item, inv.Net)
		}
	}
}
