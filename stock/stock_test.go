package stock

import (
	"strings"
	"testing"
	"time"

	"harbour/money"
)

func TestValue(t *testing.T) {
	for _, c := range []struct {
		lines string
		want  money.Amount
		short bool
	}{
		{"D;A;A;2011-03-01;10;0.125;GBP\nC;A;1", 12, false},
		{"D;A;A;2011-03-01;10;0.135;GBP\nC;A;1", 14, false},
		{"D;A;A;2011-03-01;10;-0.125;GBP\nC;A;1", -12, false},
		{"D;A;A;2011-03-01;1;0.004;GBP\nD;A;A;2011-04-01;1;0.004;GBP\nC;A;2", 1, false},
		{"D;A;A;2009-03-01;10;0.25;GBP\nC;A;1", 12, false},      // half
		{"D;A;A;2007-03-01;10;2.55;GBP\nC;A;1", 26, false},      // a tenth is 25.5 pence
		{"D;A;A;2009-03-01;10;0.0575;EUR\nC;A;1", 2, false},     // half of 5 pence
		{"D;A;A;2011-03-01;10;2000;GBP\nC;A;0.0004", 80, false}, // no quantity is too small to count
		{"D;A;A;2011-03-01;10;2000;GBP\nC;A;10.0004", 2000080, true},
		{"D;A;A;2011-03-01;0.1;1;GBP\nD;A;A;2011-03-02;0.2;1;GBP\nC;A;0.3", 30, false},
	} {
		items, err := Read(strings.NewReader(c.lines))
		if err != nil {
			t.Fatal(err)
		}
		got, short := items[0].Value(time.Date(2011, 12, 31, 0, 0, 0, 0, time.UTC))
		if got != c.want || short != c.short {
			t.Errorf("%s: %v %v", c.lines, got, short)
		}
	}
}
