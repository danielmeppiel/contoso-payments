package instalment

import (
	"testing"
	"time"

	"harbour/money"
)

func TestMake(t *testing.T) {
	a, err := money.Parse("300")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Make(a, 3, time.Date(2011, 6, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(p.Parts) != 3 || p.Parts[1].Left.String() != "100.00" {
		t.Fatalf("%+v %v", p, err)
	}
	if _, err := Make(a, 48, time.Time{}); err == nil {
		t.Error("four years is too long")
	}
}
