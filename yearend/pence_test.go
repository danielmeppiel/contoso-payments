package yearend

import (
	"strings"
	"testing"

	"harbour/ledger"
)

func TestHalves(t *testing.T) {
	read, err := ledger.Read(strings.NewReader(`1;2011-10-03;A;;1,00;0,00;1,00
2;2011-11-03;B;;2,01;0,00;2,01
C2;2011-12-03;C;;-0,01;0,00;-0,01
`))
	if err != nil {
		t.Fatal(err)
	}
	text := Print(read, 2011)
	for _, want := range []string{
		"Average of 2 invoices                1.50 \n", // 1.505
		"Reserve for returns                  0.04 \n", // 1.5 percent of 3.00 is 0.045
		"Best month                       November \n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing in\n%s", want, text)
		}
	}
}
