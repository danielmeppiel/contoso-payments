package bank

import (
	"strings"
	"testing"
)

const file = `HDR HARBOUR   110531
110503 C 00000009431 INV 1041 MILLER
110504 D 00000000500 CHARGES
TRL 00002 C 00000008931`

func TestRead(t *testing.T) {
	payments, err := Read(strings.Split(file, "\n"))
	if err != nil || len(payments) != 2 || payments[0].Amount.String() != "94.31" {
		t.Fatalf("%v %v", payments, err)
	}
	if _, err := Read(strings.Split(file, "\n")[:3]); err == nil {
		t.Error("half a file is no file")
	}
}
