package invoice

import "testing"

func TestTotals(t *testing.T) {
	inv, err := Make(Order{Items: []Item{{Name: "Rope", Quantity: 3, Price: "10.00", Tax: "S"}}})
	if err != nil || inv.Net.String() != "30.00" || inv.Gross.String() != "36.00" {
		t.Fatalf("%+v %v", inv, err)
	}
}

func TestLinesRoundHalfToEven(t *testing.T) {
	inv, err := Make(Order{Items: []Item{
		{Name: "Twine", Quantity: 1.5, Price: "0.67", Tax: "S"},   // 1.005 -> 1.00, tax 0.20
		{Name: "Twine", Quantity: 1.5, Price: "0.67", Tax: "S"},   // 1.005 -> 1.00, tax 0.20
		{Name: "Tar", Quantity: 0.5, Price: "2.03", Tax: "R"},     // 1.015 -> 1.02, tax 0.051 -> 0.05
		{Name: "Pins", Quantity: 1, Price: "0.30", Tax: "R"},      // tax 0.015 -> 0.02
		{Name: "Pegs", Quantity: 1, Price: "0.10", Tax: "R"},      // tax 0.005 -> 0.00
		{Name: "Credit", Quantity: 1.5, Price: "-0.67", Tax: "Z"}, // -1.005 -> -1.00
	}})
	if err != nil {
		t.Fatal(err)
	}
	want := [][2]string{{"1.00", "0.20"}, {"1.00", "0.20"}, {"1.02", "0.05"}, {"0.30", "0.02"}, {"0.10", "0.00"}, {"-1.00", "0.00"}}
	for i, l := range inv.Lines {
		if l.Net.String() != want[i][0] || l.Tax.String() != want[i][1] {
			t.Errorf("line %d: %s %s, want %v", i+1, l.Net, l.Tax, want[i])
		}
	}
	if inv.Net.String() != "2.42" || inv.Tax.String() != "0.47" || inv.Gross.String() != "2.89" {
		t.Errorf("totals %s %s %s", inv.Net, inv.Tax, inv.Gross)
	}
}

func TestDiscountsRoundOnce(t *testing.T) {
	// 1,025.65 less 2.5 percent is 1,000.00875, then the volume discount applies to the exact amount.
	inv, err := Make(Order{Items: []Item{{Name: "Chain", Quantity: 1, Price: "1025.65", Tax: "S", Discount: 2.5}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := inv.Lines[0].Net.String(); got != "975.01" {
		t.Errorf("net %s", got)
	}
}
