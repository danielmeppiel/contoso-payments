package statement

import (
	"testing"

	"harbour/invoice"
)

func render(t *testing.T, o invoice.Order) string {
	t.Helper()
	inv, err := invoice.Make(o)
	if err != nil {
		t.Fatal(err)
	}
	text, err := Print(inv)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestExampleUnchanged(t *testing.T) {
	got := render(t, invoice.Order{Number: "1041", Customer: "Miller & Sons, Dover", Paid: "50", Returned: []int{2},
		Items: []invoice.Item{
			{Name: "Rope, 12 mm", Quantity: 25, Price: "3.20", Tax: "S"},
			{Name: "Lamp oil", Quantity: 4, Price: "7.95", Tax: "R", Discount: 10},
		}})
	want := "HARBOUR SUPPLIES        Invoice 1041\nMiller & Sons, Dover\n\n" +
		" 1 Rope, 12 mm            25.000        80.00        16.00\n" +
		" 2 Lamp oil                4.000        28.62         1.43\n" +
		"                                       108.62        17.43\n" +
		"TOTAL                                               126.05\n" +
		"RETURNED Lamp oil                                   -30.05\n" +
		"PAID                                                 50.00\n" +
		"PLEASE PAY                                           46.00\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Zero tax on a negative line, a returned free sample and a paid "-0" printed as -0.00
// with floating point pounds; customers still get that.
func TestNegativeZeroUnchanged(t *testing.T) {
	got := render(t, invoice.Order{Number: "7", Customer: "Free & Credit", Paid: "-0", Returned: []int{2},
		Items: []invoice.Item{
			{Name: "Deposit back", Quantity: 1, Price: "-5", Tax: "Z"},
			{Name: "Sample", Quantity: 1, Price: "0", Tax: "S"},
			{Name: "Credit", Quantity: 2, Price: "-0.10", Tax: "R"},
		}})
	want := "HARBOUR SUPPLIES        Invoice 7\nFree & Credit\n\n" +
		" 1 Deposit back            1.000        -5.00        -0.00\n" +
		" 2 Sample                  1.000         0.00         0.00\n" +
		" 3 Credit                  2.000        -0.20        -0.01\n" +
		"                                        -5.20        -0.01\n" +
		"TOTAL                                                -5.21\n" +
		"RETURNED Sample                                      -0.00\n" +
		"PAID                                                 -0.00\n" +
		"WE OWE YOU                                            5.21\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestHalfPenniesRounded(t *testing.T) {
	got := render(t, invoice.Order{Number: "8", Customer: "Half", Returned: []int{1},
		Items: []invoice.Item{
			{Name: "Twine", Quantity: 1.5, Price: "0.67", Tax: "S"},
			{Name: "Twine", Quantity: 1.5, Price: "0.67", Tax: "S"},
			{Name: "Tar", Quantity: 0.5, Price: "2.03", Tax: "R"},
			{Name: "Pins", Quantity: 1, Price: "0.30", Tax: "R"},
		}})
	want := "HARBOUR SUPPLIES        Invoice 8\nHalf\n\n" +
		" 1 Twine                   1.500         1.00         0.20\n" +
		" 2 Twine                   1.500         1.00         0.20\n" +
		" 3 Tar                     0.500         1.02         0.05\n" +
		" 4 Pins                    1.000         0.30         0.02\n" +
		"                                         3.32         0.47\n" +
		"TOTAL                                                 3.79\n" +
		"RETURNED Twine                                       -1.20\n" +
		"PAID                                                  0.00\n" +
		"PLEASE PAY                                            2.59\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
