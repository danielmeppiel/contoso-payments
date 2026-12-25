package money

import "testing"

func TestString(t *testing.T) {
	for text, want := range map[string]string{"1234.5": "1,234.50", "-12": "-12.00", "1,000,000": "1,000,000.00"} {
		a, err := Parse(text)
		if err != nil || a.String() != want {
			t.Errorf("%s: %v, %v", text, a, err)
		}
	}
}

func TestParseRoundsHalfToEven(t *testing.T) {
	for text, want := range map[string]Amount{
		"1.005": 100, "1.015": 102, "-1.005": -100, "-1.015": -102, "1.0051": 101,
		"0.005": 0, "-0.005": 0, "2.675": 268, "1e3": 100000, "0.1": 10,
	} {
		if a, err := Parse(text); err != nil || a != want {
			t.Errorf("%s: got %d, %v; want %d", text, a, err, want)
		}
	}
}

func TestParseRejects(t *testing.T) {
	for _, text := range []string{"", "abc", "NaN", "Inf", "-infinity", "1e400", "1e30"} {
		if a, err := Parse(text); err == nil {
			t.Errorf("%s: got %d, want an error", text, a)
		}
	}
}

func TestStringPence(t *testing.T) {
	for a, want := range map[Amount]string{
		0: "0.00", 5: "0.05", -5: "-0.05", 123456789: "1,234,567.89", -100000: "-1,000.00",
		-9223372036854775808: "-92,233,720,368,547,758.08",
	} {
		if got := a.String(); got != want {
			t.Errorf("%d: got %s, want %s", int64(a), got, want)
		}
	}
}
