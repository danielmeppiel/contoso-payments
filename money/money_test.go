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
