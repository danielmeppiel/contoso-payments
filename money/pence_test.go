package money

import (
	"encoding/json"
	"testing"
)

func TestHalfAPenny(t *testing.T) {
	for text, want := range map[string]Amount{
		"1.005": 100, "1.015": 102, "-1.005": -100, "(1.015)": -102, "8.165": 816, "2.675": 268, "1.0051": 101,
		"10000000.000000000001": 1000000000, // a floating point number can't tell, so it has always passed
	} {
		if a, err := Parse(text); err != nil || a != want {
			t.Errorf("%s: %v, %v", text, a, err)
		}
	}
	if a, err := Parse("10000000.004"); err == nil {
		t.Errorf("rounding down makes %v of too much", a)
	}
}

func TestSmallAmounts(t *testing.T) {
	for a, want := range map[Amount]string{0: "0.00", -5: "-0.05", 5: "0.05", -123456: "-1,234.56", -99999: "-999.99"} {
		if a.String() != want {
			t.Errorf("%d: %s", int64(a), a)
		}
	}
}

func TestJSON(t *testing.T) {
	var a Amount
	for _, c := range []struct {
		text string
		want Amount
		sane bool
	}{{"1.005", 100, true}, {"null", 100, true}, {"-1.015", -102, true}, {"1e300", 0, false}, {"10000000.004", 0, false}, {"null", 0, false}} {
		if err := json.Unmarshal([]byte(c.text), &a); err != nil || a.Sane() != c.sane || (c.sane && a != c.want) {
			t.Errorf("%s: %v, %v", c.text, a, err)
		}
	}
	if err := json.Unmarshal([]byte(`"5"`), &a); err == nil {
		t.Error("text is no amount")
	}
}
