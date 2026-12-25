package interest

import (
	"testing"
	"time"

	"harbour/money"
)

func TestFor(t *testing.T) {
	due := time.Date(2011, 5, 31, 0, 0, 0, 0, time.UTC)
	a, err := money.Parse("730.00")
	if err != nil {
		t.Fatal(err)
	}
	if got := For(a, due, due.AddDate(0, 0, 10)).String(); got != "1.70" {
		t.Error(got)
	}
	if got := For(a, due, due).String(); got != "0.00" {
		t.Error(got)
	}
}
