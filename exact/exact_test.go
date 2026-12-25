package exact

import (
	"encoding/json"
	"math"
	"testing"
)

func TestRound(t *testing.T) {
	for _, c := range []struct {
		text   string
		places int
		want   string
	}{
		{"1.005", 2, "100"}, {"1.015", 2, "102"}, {"-1.005", 2, "-100"}, {"-1.015", 2, "-102"},
		{"0.005", 2, "0"}, {"-0.005", 2, "0"}, {"1.0049", 2, "100"}, {"1.0151", 2, "102"},
		{"1.00500000000000000000000001", 2, "101"}, {"1.01499999999999999999999999", 2, "101"},
		{"0.5", 0, "0"}, {"1.5", 0, "2"}, {"2.5", 0, "2"}, {"-2.5", 0, "-2"},
		{"0x1.8p1", 0, "3"}, {"+.5e1", 0, "5"}, {"5.", 0, "5"}, {"1_000", 0, "1000"}, {"0e999999999", 2, "0"},
		{"1e-999999999", 2, "0"}, {"0x1p-999999999", 2, "0"},
	} {
		n, err := Parse(c.text)
		if err != nil || n.Round(c.places).String() != c.want {
			t.Errorf("%s: %v, %v", c.text, n.Round(c.places), err)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for _, text := range []string{"", "nan", "inf", "-Inf", "1e400", "0b1", "1/2", " 1", "0x1"} {
		if _, err := Parse(text); err == nil {
			t.Errorf("%q is a number", text)
		}
	}
}

func TestFloat(t *testing.T) {
	for _, f := range []float64{0, math.Copysign(0, -1), 0.145, -99999.999, 1e6, 5e-324} {
		if got := FromFloat(f).Float(); math.Float64bits(got) != math.Float64bits(f) {
			t.Errorf("%v becomes %v", f, got)
		}
	}
}

func TestJSON(t *testing.T) {
	n := Of(7)
	if err := json.Unmarshal([]byte("null"), &n); err != nil || n.Cmp(Of(7)) != 0 {
		t.Errorf("null: %v %v", n.Float(), err)
	}
	for _, text := range []string{`"5"`, `""`, "true", "[5]", "{}", "1e400"} {
		if err := json.Unmarshal([]byte(text), &n); err == nil {
			t.Errorf("%s is a number", text)
		}
	}
}
