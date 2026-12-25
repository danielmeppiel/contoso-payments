package money

import "testing"

func TestString(t *testing.T) {
	for text, want := range map[string]string{
		"1234.5":    "1,234.50",
		"-12":       "-12.00",
		"1,000,000": "1,000,000.00",
		"(7.25)":    "-7.25",
		"£3":        "3.00",
	} {
		a, err := Parse(text)
		if err != nil || a.String() != want {
			t.Errorf("%s: %v, %v", text, a, err)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for _, text := range []string{"", "ten", "1.2.3", "2e9", "nan"} {
		if a, err := Parse(text); err == nil {
			t.Errorf("%q gives %v", text, a)
		}
	}
}
