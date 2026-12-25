package cheque

import (
	"testing"

	"harbour/money"
)

func TestWords(t *testing.T) {
	for text, want := range map[string]string{
		"1.05":      "one pound and 05 pence",
		"94.31":     "ninety-four pounds and 31 pence",
		"12,016.40": "twelve thousand and sixteen pounds and 40 pence",
	} {
		a, err := money.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := Words(a); got != want {
			t.Errorf("%s: %s", text, got)
		}
	}
}
