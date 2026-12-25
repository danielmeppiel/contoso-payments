package main

import (
	"fmt"
	"strings"
)

// handMade lists the cases that nobody should leave to chance.
func handMade(cmd string) []testCase {
	var out []testCase
	put := func(in string, args ...string) {
		out = append(out, testCase{cmd: cmd, args: args, in: in, name: fmt.Sprintf("by hand %d", len(out)+1)})
	}
	switch cmd {
	case "bill":
		handBill(put)
	case "account":
		handAccount(put)
	case "plan":
		handPlan(put)
	case "period":
		handPeriod(put)
	case "receipts":
		handReceipts(put)
	case "stock":
		handStock(put)
	}
	return out
}

var halves = []string{"0.005", "0.015", "0.025", "1.005", "1.015", "2.675", "2.665", "8.165", "8.175", "0.145", "10.075", "1000.005", "1000.015", "0.0149999999999999999999999", "0.0150000000000000000000001", "0.0050000000000000000000001"}

func handBill(put func(string, ...string)) {
	bill := func(items, more string) {
		put(`{"number":"1","date":"2011-05-03","account":"M12","customer":"Miller","agent":"Jones","items":[` + items + `]` + more + `}`)
	}
	one := func(quantity, price, tax, more string) {
		bill(fmt.Sprintf(`{"name":"Thing","quantity":%s,"price":"%s","tax":"%s"}`, quantity, price, tax), more)
	}
	for _, p := range halves {
		for _, tax := range []string{"Z", "S", "R", "F", ""} {
			one("1", p, tax, "")
			one("-1", p, tax, `,"collected":true`)
		}
		one("1", "0", "Z", `,"paid":"`+p+`"`)
		one("1", "0", "Z", `,"paid":"-`+p+`"`)
		one("1", "0", "Z", `,"paid":"(`+p+`)"`)
	}
	for n := 1; n <= 60; n++ { // tax and foreign halves next to odd and even pennies
		p := pence(n)
		for _, tax := range []string{"R", "F"} {
			one("1", p, tax, `,"collected":true,"returned":[{"line":1}]`)
			one("-1", p, tax, `,"collected":true`)
		}
		for _, day := range []string{"2008-11-30", "2009-06-01", "2010-12-31", "2011-01-04"} {
			put(`{"date":"` + day + `","collected":true,"items":[{"quantity":1,"price":"` + p + `"},{"quantity":-1,"price":"` + p + `"},{"quantity":2,"price":"` + p + `"}],"returned":[{"line":3,"quantity":1}]}`)
		}
		for _, foreign := range []string{`"EUR","rate":0.5`, `"USD","rate":2.5`, `"EUR"`, `"JPY","rate":50`, `"JPY","rate":150`} {
			one("1", p, "Z", `,"collected":true,"currency":`+foreign)
		}
		one("2", p, "R", `,"collected":true,"returned":[{"line":1,"quantity":1},{"line":1,"quantity":0.5},{"line":1}]`)
		one(fmt.Sprint(n), "1", "Z", `,"collected":true,"currency":"JPY"`)
	}
	for _, p := range []string{"0", "0.004", "0.005", "0.0051", "0.0099999", "0.01", "49.98", "49.99", "49.994", "49.995", "49.99999999", "50", "50.01"} {
		for _, day := range []string{"2009-01-01", "2010-01-01", "2011-01-04"} {
			put(`{"date":"` + day + `","items":[{"quantity":1,"price":"` + p + `","tax":"Z"}]}`)
		}
		one("1", p, "Z", `,"collected":true`)
	}
	// Two unrounded amounts that would reach 50 or a penny together, but don't when rounded.
	bill(`{"quantity":1,"price":"24.998"},{"quantity":1,"price":"25.004"}`, "")
	bill(`{"quantity":1,"price":"24.994"},{"quantity":1,"price":"25.006"}`, "")
	bill(`{"quantity":1,"price":"0.004"},{"quantity":1,"price":"0.004"},{"quantity":1,"price":"0.004"}`, "")
	bill(`{"quantity":1,"price":"24.995"},{"quantity":1,"price":"25.005"}`, "")
	for _, p := range []string{"999.99", "999.999999", "999.9999999", "999.99999999999999999999", "1000", "1000.0000001", "9999.99", "9999.9999999", "10000", "10000.01", "1250", "1249.9999999999"} {
		one("1", p, "S", "")
		one("-1", p, "S", "")
		one("0.1", p, "S", "")
		bill(`{"quantity":1,"price":"`+p+`","discount":20}`, "")
		bill(`{"quantity":2,"price":"`+p+`","discount":50}`, "")
	}
	for _, class := range []string{"A", "B", "C", "D", "a", ""} {
		for _, d := range []string{"0", "10", "33.3", "100"} {
			bill(`{"quantity":3,"price":"17.35","discount":`+d+`},{"quantity":100,"price":"0.145","discount":`+d+`},{"code":"ROPE12","quantity":500}`, `,"class":"`+class+`"`)
		}
	}
	for _, code := range []string{"ROPE08", "ROPE12", "CHAIN", "SCREW4", "NAIL", "RIVET", "OIL", "WICK", "COAL", "CHART", "ALMANAC", "HOIST", "VARNISH", "CLOTH", "cloth", "NONE"} {
		for _, n := range []string{"-5", "0", "1", "10", "49.99999999999999999999", "50", "99.999", "100", "249", "250", "499", "500", "999.999", "1000", "1010", "1030"} {
			bill(`{"code":"`+code+`","quantity":`+n+`}`, "")
		}
	}
	for _, back := range []string{`{"line":1}`, `{"line":1,"quantity":0}`, `{"line":1,"quantity":-2}`, `{"line":1,"quantity":4}`, `{"line":1,"quantity":1},{"line":1,"quantity":1},{"line":1,"quantity":1}`,
		`{"line":0}`, `{"line":3}`, `{"line":-1}`, `{"line":2}`, `{}`, `null`, `{"line":1,"quantity":3.0000000000000000000001}`, `{"line":1,"quantity":0.0000000001}`, `{"line":1.5}`} {
		bill(`{"quantity":3,"price":"3.335"},{"quantity":-1,"price":"2"}`, `,"returned":[`+back+`]`)
	}
	bill(`{"quantity":1,"price":"0"}`, `,"returned":[{"line":1}]`)
	for _, c := range []string{"EUR", "USD", "NOK", "JPY", "GBP", "", "CHF"} {
		for _, rate := range []string{"0", "null", "1.17", "0.01", "0.00999999", "1000", "1000.0001", "-1", "123.456789", "1e2", "1e-400"} {
			one("1", "100.01", "Z", `,"currency":"`+c+`","rate":`+rate)
			one("1", "100.01", "Z", `,"currency":"`+c+`","rate":`+rate+`,"paid":"200"`)
		}
	}
	for _, paid := range []string{"0.01", "0.99", "1", "1.01", "2", "11", "19", "20", "21", "99.99", "100", "101", "110", "121", "999", "1000", "1001", "1100", "1121.21", "12000", "100000", "120001.10", "999999.99", "999999.995", "999999.985", "1000000", "1,000,000", "9999999.99", "10000000.004", "10000000", "0x1p4", ".5", "5.", "1e-999999999", "1e-3", "", " ", "abc", "£ 5", "£5", "(5)", "-5", "((5))", "\u00a05"} {
		one("1", "0", "Z", `,"paid":"`+paid+`"`)
	}
	for _, n := range []string{"-0.0001", "-0", "0.0005", "0.0015", "2.0005", "99999.999", "99999.9999", "-99999.999", "1e-400", "null"} {
		one(n, "10", "Z", `,"returned":[{"line":1}]`)
	}
	one("1", "-1", "Z", "")
	one("1", "-0.00", "Z", "")
	put(`{"date":"2011-05-03","items":[]}`)
	put(`{"date":"2011-05-03","items":[],"paid":"1"} trailing`)
	put(`{"date":"2011-05-03","items":[{"code":"OIL","quantity":2,"name":"Old"}],"ITEMS":[{"quantity":3}]}`)
	put(`{"date":"2011-05-03","items":[{"code":"OIL","quantity":2}],"items":null}`)
	put(`{"date":"2011-05-03","rate":1e999,"rate":1}`)
	put(`{"date":"2011-05-03","number":"\ud800x` + "\xff" + `"}`)
	put(`{"date":"2011-05-03"`)
	put("")
	put("null")
}

func handAccount(put func(string, ...string)) {
	account := func(opening, entries, overdue string) {
		put(`{"account":"M12","customer":"Miller","date":"2011-05-31","opening":` + opening + `,"entries":[` + entries + `],"overdue":[` + overdue + `]}`)
	}
	for _, h := range halves {
		for _, sign := range []string{"", "-"} {
			account(sign+h, "", "")
			account("0", `{"date":"2011-05-01","text":"x","amount":`+sign+h+`},{"date":"2011-05-01","text":"y","amount":`+sign+h+`}`, "")
			account("0", "", `{"number":"7","due":"2011-05-01","amount":`+sign+h+`}`)
		}
	}
	for _, n := range []int{0, 1, 14, 15, 16, 30, 31, 45, 46} {
		var e []string
		for i := 0; i < n; i++ {
			e = append(e, fmt.Sprintf(`{"date":"2011-05-%02d","text":"Entry %d","amount":%s}`, 31-i%7, i, []string{"1.005", "-1.005", "2.00", "-0.01", "1.015"}[i%5]))
		}
		account("10", strings.Join(e, ","), "")
	}
	for days := 1; days <= 12; days++ { // 365 pounds at 8.5 percent: 8.5 pence a day
		for _, a := range []string{"365", "36.5", "73", "730", "-365", "364.995"} {
			account("0", "", fmt.Sprintf(`{"number":"7","due":"2011-05-%02d","amount":%s}`, 31-days, a))
		}
	}
	for _, due := range []string{"2011-05-31", "2011-06-01", "2011-05-30", "2011-05-01", "2011-04-30", "2011-04-01", "2011-03-31", "2011-03-02", "2011-03-01", "2009-06-30", "2008-12-31", "2008-06-30", "1990-01-01", "1719-02-01", "1700-01-01", "0001-01-01", "0000-01-01", "2011-5-1"} {
		account("5", "", `{"number":"7","due":"`+due+`","amount":123.45},{"number":"8","due":"`+due+`","amount":-10}`)
	}
	for _, day := range []string{"2016-12-31", "2017-01-01", "2018-01-02", "2019-01-01", "2020-07-01", "2022-07-01", "2023-01-01", "2023-07-01", "2024-02-29", "9999-12-31"} {
		put(`{"date":"` + day + `","overdue":[{"number":"1","due":"2016-12-30","amount":365},{"number":"2","due":"2008-06-29","amount":1000}]}`)
	}
	for _, opening := range []string{"10000000", "10000000.004", "10000000.0000000000001", "-10000000.01", "1e9", "1e-999999999", "null", `"5"`, "9999999.995", "1e999", "-0", "-0.0049"} {
		account(opening, "", "")
		account("1", `{"date":"x","amount":`+opening+`}`, "")
		account("1", "", `{"due":"2011-05-31","amount":`+opening+`}`)
	}
	put(`{"date":"2011-05-31","opening":1e9,"opening":5}`)
	put(`{"date":"2011-05-31","opening":5,"opening":null}`)
	put(`{"DATE":"2011-05-31","Opening":5,"entries":[{"amount":7,"text":"a"},{"amount":1}],"entries":[{"text":"b"}]}`)
	put(`{"date":"2011-05-31","opening":"x","opening":5}`)
	put(`{"date":"2011-02-30"}`)
	put(`[]`)
}

func handPlan(put func(string, ...string)) {
	plan := func(a string, months int, start string) {
		put(fmt.Sprintf(`{"customer":"Miller","amount":%s,"months":%d,"start":"%s"}`, a, months, start))
	}
	for months := 0; months <= 37; months++ {
		for _, a := range []string{"100", "1000", "1234.565", "1234.575", "9999999.99", "0.01", "400.20", "400.60", "360"} {
			plan(a, months, "2011-01-31")
		}
		least := months * 1000
		if months > 6 {
			least = months * 100000 * 10 / 1025
		}
		for d := -2; d <= 2; d++ { // around the smallest instalment, with parts of a penny
			for _, more := range []string{"", "4", "49", "5", "6", "9999999", "999", "8", "68", "66", "2683"} {
				plan(pence(max(0, least+d))+more, months, "2011-05-01")
			}
		}
	}
	for _, a := range []string{"0", "-5", "10000000", "10000000.004", "10000000.01", "1e-999999999", "null", "29.996", "30", "29.9999999", "29.99999"} {
		plan(a, 3, "2011-05-01")
	}
	plan("68.29", 7, "2011-05-01")
	plan("68.2926829", 7, "2011-05-01")
	plan("68.295", 7, "2011-05-01")
	plan("100", 2, "2011-02-29")
	plan("100", 6, "9999-10-31")
	put(`{"amount":1e9,"amount":100,"Months":3,"start":"2011-05-01"}`)
}

func handPeriod(put func(string, ...string)) {
	all := func(in string) {
		put(in, "commission", "2011-05")
		put(in, "tax", "2011-2")
		put(in, "year", "2011")
	}
	row := func(number, day, who, net, tax, gross string) string {
		return strings.Join([]string{number, day, who, "Jones", net, tax, gross}, ";") + "\n"
	}
	for _, n := range []string{"0,01", "0,03", "0,09", "0,15", "0,21", "0,33", "1,17", "1,23", "120,00", "0,00", "1199,99", "9999999,99"} {
		for _, sign := range []string{"", "-"} {
			for _, day := range []string{"2011-05-03", "2011-04-04"} {
				all(row("K1", day, "", "", "", sign+n))
			}
		}
	}
	for _, day := range []string{"2008-11-30", "2009-11-30", "2010-05-01", "2011-01-03", "2011-01-04"} {
		put(row("K1", day, "", "", "", "117,50"), "year", day[:4])
		put(row("K1", day, "", "", "", "-1,15"), "year", day[:4])
	}
	// Sales at the steps, and commissions of half a penny next to odd and even ones.
	for _, n := range []string{"0,50", "1,50", "2,50", "3,50", "0,10", "4999,99", "5000,00", "5000,01", "5000,50", "20000,00", "19999,99", "20000,10", "20000,30", "20000,50", "20000,70", "123456,78", "1,00", "3,00", "5,00", "7,00"} {
		for _, sign := range []string{"", "-"} {
			all(row("1", "2011-05-31", "M12", sign+n, "0,00", sign+n))
			all(row("1", "2011-05-31", "M12", sign+n, "0,00", sign+n) + row("C1", "2011-05-31", "M13", "-1,00", "-0,20", "-1,20"))
			put(row("1", "2011-12-31", "M12", sign+n, "0,00", sign+n), "year", "2011")
		}
	}
	for n := 1; n <= 9; n += 2 { // halves in the average, with 2 and 4 invoices
		x := fmt.Sprintf("0,%02d", n)
		all(row("1", "2011-05-01", "A", x, "0,00", x) + row("2", "2011-05-01", "B", "0,00", "0,00", "0,00"))
		all(row("1", "2011-05-01", "A", "-"+x, "0,00", "-"+x) + row("2", "2011-05-01", "B", "0,00", "0,00", "0,00"))
	}
	for _, gross := range []string{"1,19", "1,20", "1,21", "1,22", "1,18"} {
		all(row("1", "2011-05-01", "A", "1,00", "0,20", gross))
		all(row("K1", "2011-05-01", "A", "1,00", "0,20", gross))
		all(row("P1", "2011-05-01", "A", "-1,00", "-0,20", "-"+gross))
	}
	ties := ""
	for _, who := range []string{"Zed", "Abe", "Moe", "Kim", "Bob", "Cat", "ada", ""} {
		ties += row("1", "2011-07-01", who, "10,00", "2,00", "12,00")
	}
	all(ties)
	all(ties + row("1", "2011-07-01", "Moe", "0,01", "0,00", "0,01"))
	for _, s := range []string{"1200,00", "1199,99", "-0,01", "-1,00", "-1,01", "0,99"} {
		all(row("1", "2011-05-01", "A", s, "0,00", s) + row("P1", "2011-05-01", "A", s, "0,00", s))
	}
	for _, s := range []string{"1,0", "1.00", "", "1,234,00", "10000000,00", "10000000,01", "1,e2", "0x1,p4", "abc,00", ",50", "-,50", "1_0,00", "Inf,00"} {
		all(row("1", "2011-05-01", "A", s, "0,00", s))
	}
	all(row("K1", "2011-05-01", "", "", "0,00", "1,00"))
	all(row("I", "2011-05-01", "", "", "", "1,00"))
	all(row("1", "2011-05-32", "", "1,00", "0,00", "1,00"))
	all("1;2;3\n")
	all("")
	all(" \r\n\n")
	all(row("1", "0000-05-01", "A", "1,00", "0,00", "1,00"))
	put(row("1", "0000-05-01", "A", "1,00", "0,00", "1,00"), "year", "0")
	all(strings.Repeat("x", 70000))
	for _, args := range [][]string{{}, {"tax"}, {"year", "x"}, {"year", "+2011"}, {"week", "1"}, {"tax", ""}, {"tax", "2011-2", "x"}} {
		put("", args...)
	}
}

func handReceipts(put func(string, ...string)) {
	bank := func(open string, pays ...string) {
		sum := 0
		for _, p := range pays {
			var n int
			fmt.Sscanf(p[9:20], "%d", &n)
			if p[7] == 'D' {
				n = -n
			}
			sum += n
		}
		letter := "C"
		if sum < 0 {
			letter, sum = "D", -sum
		}
		in := open + "HDR HARBOUR   110531\n" + strings.Join(append(pays, ""), "\n") + fmt.Sprintf("TRL %05d %s %011d\n", len(pays), letter, sum)
		put(in)
		put(strings.ReplaceAll(in, "\n", "\r\n"))
	}
	pay := func(letter string, n int, text string) string { return fmt.Sprintf("110503 %s %011d %s", letter, n, text) }
	const three = "1041;M12;2011-05-03;100.00\n1042;M12;2011-05-01;50\n1043;M13;2011-05-02;100\n"
	for _, d := range []int{-51, -50, -7, -6, -5, -4, -1, 0, 1, 4, 5, 6, 7, 4994, 4995, 5000, 5005, 5006, 9000} {
		bank(three, pay("C", 10000+d, "INV 1041"))
		bank(three, pay("C", 10000+d, "MILLER"))
		bank(three, pay("C", 10000+d, "INV 1041"), pay("C", 5000, ""), pay("D", 700, "CHARGES"), pay("C", 5000, "1043"))
	}
	for _, h := range halves {
		for _, sign := range []string{"", "-"} {
			for _, n := range []int{0, 1, 2, 5, 6, 7, 100, 101, 102} {
				bank("1;A;2011-05-01;"+sign+h+"\n2;A;2011-05-01;5\n", pay("C", n, "1"))
			}
		}
	}
	bank("1;A;2011-05-01;0.05\n", pay("C", 0, "1"))
	bank("1;A;2011-05-01;0.05\n", pay("D", 0, "1"))
	bank("1;A;2011-05-01;0.04\n1;A;2011-05-01;0.05\n", pay("C", 9, "1"), pay("C", 9, "1"))
	bank("", pay("D", 99999999999, "ALL"), pay("C", 99999999999, "BACK"))
	bank("")
	for _, open := range []string{"1;A;2011-05-01;10000000.004\n", "1;A;2011-05-01;0x1p4\n", "1;A;2011-05-01;1e-999999999\n", "1;A;2011-05-01;(5)\n", "1;A;2011-05-01\n", "1;A;2011-05-01;x\n", ";;2011-05-01;1,094.31\n", "1;A;2011-02-29;1\n", "\n  \n"} {
		bank(open, pay("C", 1600, "1"))
	}
	for _, t := range []string{"TRL 00001 C 00000000001", "TRL 00000 C 00000000001", "TRL 00000 C 00000000000", "TRL 00000 D 00000000000", "TRL 00000 C 0000000000", "TRL +0000 C 00000000000", "TRL 00000 X 00000000000", "TRL 00000 C +0000000000", "", "TRL", "110503 C 0000000001", "trl"} {
		put("HDR x\n" + t + "\n")
	}
	put("")
	put("1;A;2011-05-01;5\n")
	put("HDR x\n110503 C 00000000500\nTRL 00001 C 00000000500")
	put("HDR x\n110503xC 00000000500Überweisung\nTRL 00001xC 00000000500\nrubbish")
}

func handStock(put func(string, ...string)) {
	stock := func(day, cost, currency, came, quantity, count string) {
		in := "D;A;Thing;" + came + ";" + quantity + ";" + cost + ";" + currency + "\n"
		if count != "" {
			in += "C;A;" + count + "\n"
		}
		put(in, day)
	}
	const day = "2011-12-31"
	for _, h := range halves {
		for _, sign := range []string{"", "-"} {
			stock(day, sign+h, "GBP", "2011-03-01", "10", "1")
			stock(day, sign+h, "GBP", "2011-03-01", "1", "3")
			stock(day, sign+h, "GBP", "2009-03-01", "10", "2")
			stock(day, sign+h, "GBP", "2007-03-01", "10", "10")
		}
	}
	for n := 1; n <= 40; n++ { // halves after age and conversion
		c := pence(n)
		stock(day, c, "", "2009-01-01", "9", "1")
		stock(day, "-"+c, "", "2009-01-01", "9", "1")
		stock(day, c, "", "2006-01-01", "9", "1")
		for _, x := range [][2]string{{"USD", "0.008"}, {"EUR", "0.00575"}, {"NOK", "0.04375"}, {"JPY", "0.6425"}} {
			stock(day, x[1], x[0], "2011-01-01", "99", fmt.Sprint(n))
			stock(day, "-"+x[1], x[0], "2011-01-01", "9", fmt.Sprint(n))
		}
	}
	for _, came := range []string{"2009-12-30", "2009-12-31", "2010-01-01", "2007-12-30", "2007-12-31", "2008-01-01", "2012-05-05"} {
		stock(day, "1.95", "EUR", came, "10", "7")
	}
	for _, d := range []string{"2010-02-28", "2010-03-01", "2010-03-02", "2012-02-29", "2012-03-01"} {
		stock(d, "1.95", "GBP", "2008-02-29", "10", "7")
	}
	for _, count := range []string{"", "0", "-0", "-1e-400", "0.0004", "0.0005", "0.00050000000001", "0.001", "10", "10.0004", "10.0005", "10.0006", "10.00000000000000000001", "9.9999", "1000000", "1000000.1", "-1", "1e-999999999", "0x1p4", "nan", "x"} {
		stock(day, "100", "GBP", "2011-03-01", "10", count)
		stock(day, "9999999.99", "GBP", "2011-03-01", "10", count)
	}
	for _, cost := range []string{"10000000", "10000000.004", "£1,000", "(5)", "0x1p-4", "x", ""} {
		stock(day, cost, "GBP", "2011-03-01", "10", "3")
	}
	for _, c := range []string{"CHF", "eur", "", "GBP", "JPY"} {
		stock(day, "10", c, "2011-03-01", "10", "3")
	}
	put("D;A;a;2011-03-01;10;1.005;GBP\nD;A;b;2011-02-01;10;2.005;EUR\nD;B;c;2011-02-01;10.5;3;NOK\nC;A;25\nC;B;1\nC;B;2\n", day)
	put("D;B;same day, first;2011-03-01;10;1;GBP\nD;B;x;2011-03-01;10;2;GBP\nC;B;5\nD;B;x;2011-03-01;10;3;GBP\r\n\n", day)
	put("C;A;1\nD;A;a;2011-03-01;10;1.005;GBP\n", day)
	put("", day)
	put("", "2011-02-29")
	put("")
	put("X;1\n", day)
	put("D;Ankerkette groß;"+strings.Repeat("ü", 30)+";2011-03-01;10;1.005;GBP\n", day)
}
