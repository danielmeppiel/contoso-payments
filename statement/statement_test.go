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

// Orders with NaN, infinities, amounts beyond whole pence in an int64 and zeros with a
// minus sign were accepted with floating point pounds; customers still get the same.
func TestOddAmountsUnchanged(t *testing.T) {
	head := func(n, c string) string { return "HARBOUR SUPPLIES        Invoice " + n + "\n" + c + "\n\n" }
	for _, c := range []struct {
		order invoice.Order
		want  string
	}{
		{invoice.Order{Number: "1", Customer: "NaN price", Items: []invoice.Item{{Name: "a", Quantity: 1, Price: "NaN", Tax: "S"}}},
			head("1", "NaN price") +
				" 1 a                       1.000          NaN          NaN\n" +
				"                                          NaN          NaN\n" +
				"TOTAL                                                  NaN\n" +
				"PAID                                                  0.00\n" +
				"PLEASE PAY                                             NaN\n"},
		{invoice.Order{Number: "2", Customer: "Infinity", Paid: "-inf", Returned: []int{2}, Items: []invoice.Item{
			{Name: "a", Quantity: 2, Price: "Inf", Tax: "S", Discount: -5},
			{Name: "b", Quantity: -1, Price: "-inf", Tax: "Z"}}},
			head("2", "Infinity") +
				" 1 a                       2.000          NaN          NaN\n" +
				" 2 b                      -1.000          NaN          NaN\n" +
				"                                          NaN          NaN\n" +
				"TOTAL                                                  NaN\n" +
				"RETURNED b                                             NaN\n" +
				"PAID                                                  -Inf\n" +
				"PLEASE PAY                                             NaN\n"},
		{invoice.Order{Number: "3", Customer: "Overflow", Paid: "1", Items: []invoice.Item{
			{Name: "a", Quantity: 1, Price: "1e10", Tax: "S", Discount: 1e308},
			{Name: "b", Quantity: 2, Price: "5", Tax: "Z"}}},
			head("3", "Overflow") +
				" 1 a                       1.000         -Inf         -Inf\n" +
				" 2 b                       2.000        10.00         0.00\n" +
				"                                         -Inf         -Inf\n" +
				"TOTAL                                                 -Inf\n" +
				"PAID                                                  1.00\n" +
				"WE OWE YOU                                            +Inf\n"},
		{invoice.Order{Number: "4", Customer: "Beyond pence", Returned: []int{1}, Items: []invoice.Item{{Name: "a", Quantity: 1, Price: "1e17", Tax: "S"}}},
			head("4", "Beyond pence") +
				" 1 a                       1.000 96,000,000,000,000,000.00 19,200,000,000,000,000.00\n" +
				"                                 96,000,000,000,000,000.00 19,200,000,000,000,000.00\n" +
				"TOTAL                                         115,200,000,000,000,000.00\n" +
				"RETURNED a                                    -115,200,000,000,000,000.00\n" +
				"PAID                                                  0.00\n" +
				"PLEASE PAY                                            0.00\n"},
		{invoice.Order{Number: "5", Customer: "Paid NaN", Paid: "nan", Items: []invoice.Item{{Name: "a", Quantity: 1, Price: "5", Tax: "S"}}},
			head("5", "Paid NaN") +
				" 1 a                       1.000         5.00         1.00\n" +
				"                                         5.00         1.00\n" +
				"TOTAL                                                 6.00\n" +
				"PAID                                                   NaN\n" +
				"PLEASE PAY                                             NaN\n"},
		{invoice.Order{Number: "6", Customer: "Signed zero", Returned: []int{1}, Items: []invoice.Item{
			{Name: "a", Quantity: 3.5, Price: "-0", Tax: "R", Discount: -5},
			{Name: "b", Quantity: 1, Price: "-1e-400", Tax: "S", Discount: -5},
			{Name: "c", Quantity: 1, Price: "10", Tax: "S"}}},
			head("6", "Signed zero") +
				" 1 a                       3.500        -0.00        -0.00\n" +
				" 2 b                       1.000        -0.00        -0.00\n" +
				" 3 c                       1.000        10.00         2.00\n" +
				"                                        10.00         2.00\n" +
				"TOTAL                                                12.00\n" +
				"RETURNED a                                            0.00\n" +
				"PAID                                                  0.00\n" +
				"PLEASE PAY                                           12.00\n"},
	} {
		if got := render(t, c.order); got != c.want {
			t.Errorf("got\n%s\nwant\n%s", got, c.want)
		}
	}
}
