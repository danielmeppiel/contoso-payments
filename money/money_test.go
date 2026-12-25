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

func TestWideFollowsFloatingPoint(t *testing.T) {
	parse := func(s string) Wide {
		w, err := ParseWide(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		return w
	}
	inf, ninf, nan := parse("Inf"), parse("-infinity"), parse("NaN")
	big := parse("92233720368547758.08") // one penny beyond an Amount
	for _, c := range []struct {
		w           Wide
		text, plain string
	}{
		{nan, "NaN", "NaN"},
		{inf, "+Inf", "+Inf"},
		{ninf, "-Inf", "-Inf"},
		{inf.Add(ninf), "NaN", "NaN"},
		{inf.Times(Factor(0)), "NaN", "NaN"},
		{inf.Times(Factor(-2)), "-Inf", "-Inf"},
		{parse("1e300").Times(parse("1e10")), "+Inf", "+Inf"},
		{big, "92,233,720,368,547,758.08", "92233720368547758,08"},
		{big.Neg().Add(parse("-0.01")), "-92,233,720,368,547,758.09", "-92233720368547758,09"},
		{parse("-0"), "-0.00", "-0,00"},
		{parse("-5").Times(Factor(0)), "-0.00", "-0,00"},
		{parse("-0").Add(parse("0")), "0.00", "0,00"},
		{parse("-0").Neg(), "0.00", "0,00"},
		{parse("-0.004").Round(), "-0.00", "-0,00"},
		{parse("1e-400"), "0.00", "0,00"},
		{parse("2.675").Round(), "2.68", "2,68"},
		{parse("1.005").Round(), "1.00", "1,00"},
	} {
		if got := c.w.String(); got != c.text {
			t.Errorf("String: got %s, want %s", got, c.text)
		}
		if got := c.w.Plain(); got != c.plain {
			t.Errorf("Plain: got %s, want %s", got, c.plain)
		}
	}
	if _, ok := big.Amount(); ok {
		t.Error("an amount beyond int64 pence fits")
	}
	if a, ok := big.Add(parse("-0.01")).Amount(); !ok || a != 9223372036854775807 {
		t.Errorf("largest Amount: %d %v", a, ok)
	}
	if parse("-0").Exact() || !parse("0").Exact() || parse("0.001").Exact() {
		t.Error("Exact")
	}
}
