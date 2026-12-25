package main

import (
	"strings"
	"testing"
)

func TestHalfToEven(t *testing.T) {
	for in, want := range map[string]string{
		"1.005": "1.00", "1.015": "1.02", "-1.005": "-1.00", "-1.015": "-1.02", "2.675": "2.68", "2.665": "2.66",
		"0.005": "0.00", "-0.005": "0.00", "-0.015": "-0.02", "1.00500000000000000000001": "1.01",
		"-1.00500000000000000000001": "-1.01", "1.0149999999999999999999999": "1.01", "-1.014": "-1.01", "-1.016": "-1.02",
	} {
		if got := show(pennies(q(in))); got != want {
			t.Errorf("%s becomes %s, not %s", in, got, want)
		}
	}
	if got := roundTo(q("128.5"), one); got.Cmp(q("128")) != 0 {
		t.Errorf("128.5 yen become %s", got)
	}
	if got := show(cutPennies(q("3.33999"))); got != "3.33" {
		t.Errorf("cut to %s", got)
	}
}

// Each figure here is worked out by hand.
func TestModels(t *testing.T) {
	for _, c := range []struct {
		cmd  string
		args []string
		in   string
		want []string
	}{
		{"bill", nil, `{"date":"2011-05-03","currency":"JPY","collected":true,"items":[{"quantity":1,"price":"3","tax":"Z"}]}`,
			[]string{"JPY, AT 128.5", " 386\n"}}, // 385.5
		{"bill", nil, `{"date":"2011-05-03","collected":true,"items":[{"quantity":2,"price":"0.15","tax":"R"}],"returned":[{"line":1,"quantity":1}]}`,
			[]string{"0.30         0.02\n", "       -0.16\n", ";-0,15;-0,01;-0,16\n"}}, // tax 0.015 and 0.0075
		{"bill", nil, `{"date":"2010-05-03","items":[{"quantity":1,"price":"49.994","tax":"Z"}]}`,
			[]string{"4.95         0.87\n", "54.94         0.87\n"}},
		{"account", nil, `{"date":"2011-05-31","overdue":[{"number":"7","due":"2011-05-30","amount":365},{"number":"8","due":"2011-05-28","amount":365}]}`,
			[]string{"1 DAYS", " 0.08\n", "3 DAYS", " 0.26\n", " 0.34\n"}}, // 0.085 and 0.255
		{"plan", nil, `{"amount":100.20,"months":7,"start":"2011-05-01"}`,
			[]string{"CHARGE                      2.50\n", "102.70", "14.67        88.03", "14.68         0.00\n"}}, // 2.505
		{"plan", nil, `{"amount":29.996,"months":3,"start":"2011-05-01"}`, []string{refused}},
		{"plan", nil, `{"amount":68.29,"months":7,"start":"2011-05-01"}`, []string{refused}},
		{"period", []string{"tax", "2011-2"}, "K1;2011-05-01;;;;;0,03\nK2;2011-05-01;;;;;0,09\n",
			[]string{"sales                              0.02\n"}}, // 0.005 and 0.015
		{"period", []string{"commission", "2011-05"}, "1;2011-05-01;;J;0,50;0,00;0,50\n2;2011-05-01;;K;1,50;0,00;1,50\n",
			[]string{"0.50          0.02\n", "1.50          0.04\n", "2.00          0.06\n"}}, // 0.015 and 0.045
		{"period", []string{"year", "2011"}, "1;2011-12-01;;;1,00;0,00;1,00\n2;2011-12-01;;;2,01;0,00;2,01\n",
			[]string{"Average of 2 invoices", " 1.50 \n", "Reserve for returns", " 0.05 \n"}}, // 1.505 and 0.04515
		{"receipts", nil, "1;A;2011-05-01;1.015\nHDR x\n110503 C 00000000097 1\nTRL 00001 C 00000000097\n",
			[]string{"0.97  1 PAID\n", "0.05  1 WRITTEN OFF\n"}},
		{"stock", []string{"2011-12-31"}, "D;A;a;2009-01-01;1;0.05;GBP\nD;B;b;2011-01-01;1;1.00;GBP\nC;A;1\nC;B;1.0001\n",
			[]string{"1.000          0.02\n", "1.000          1.00 *\n", " 1.02\n"}}, // 0.025
	} {
		got := expect(testCase{cmd: c.cmd, args: c.args, in: c.in})
		rest := got
		for _, w := range c.want {
			i := strings.Index(rest, w)
			if i < 0 {
				t.Errorf("%s %s: %q is missing in\n%s", c.cmd, c.in, w, got)
				break
			}
			rest = rest[i+len(w):]
		}
	}
}
