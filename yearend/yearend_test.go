package yearend

import (
	"strings"
	"testing"

	"harbour/ledger"
)

const rows = `1;2011-05-03;M12;;100,00;20,00;120,00
C1;2011-06-03;M12;;-150,00;-30,00;-180,00
`

func TestPrint(t *testing.T) {
	read, err := ledger.Read(strings.NewReader(rows))
	if err != nil {
		t.Fatal(err)
	}
	text := Print(read, 2011)
	for _, want := range []string{"(150.00)", "Average of 1 invoices", "May \n"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing in\n%s", want, text)
		}
	}
}
