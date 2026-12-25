package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

func pick(r *rand.Rand, from ...string) string { return from[r.Intn(len(from))] }

func chance(r *rand.Rand, percent int) bool { return r.Intn(100) < percent }

func pence(n int) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	return fmt.Sprintf("%s%d.%02d", sign, n/100, n%100)
}

var awkward = []string{"1.005", "1.015", "1.025", "2.675", "8.165", "8.175", "0.145", "1.145", "0.285", "10.075",
	"4.35", "1.115", "0.615", "64.125", "0.005", "0.015", "0.025", "0.004", "0.006", "0.0049999999999999999999999",
	"0.0050000000000000000000001", "0.01", "0.00", "0.1", "0.3", "1.1", "2.5", "1000.005", "1000.015", "0.045", "0.075"}

// amount is a number that JSON takes as well: whole pence, exact halves next to odd and
// even pennies, their nearest neighbours, and what floating point gets wrong.
func amount(r *rand.Rand, most int) string {
	n := r.Intn(most)
	if chance(r, 40) {
		n = r.Intn(400)
	}
	s := pence(n)
	switch r.Intn(12) {
	case 0, 1, 2:
		s += "5"
	case 3:
		s += pick(r, "4999999999999999999999", "5000000000000000000001", "49", "51", "500", "0000000000000001")
	case 4, 5:
		s = pick(r, awkward...)
	case 6:
		s = fmt.Sprint(n / 100)
	case 7:
		s += fmt.Sprintf("%03d", r.Intn(1000))
	case 8:
		if chance(r, 30) {
			s = pick(r, "1e-999999999", "1e-400", "5e-3", "15E-3", "1e2", "12.345e1", "0e999999999", "100.5e-2", "1.015e0")
		}
	case 9:
		if chance(r, 12) {
			s = pick(r, "9999999.99", "9999999.995", "9999999.985", "10000000", "10000000.0000000000001", "10000000.004", "10000000.01", "1e9", "1e999")
		}
	}
	return s
}

func signed(r *rand.Rand, percent int, s string) string {
	if chance(r, percent) {
		return "-" + s
	}
	return s
}

// written is an amount as people write it into a text field.
func written(r *rand.Rand, s string) string {
	switch r.Intn(30) {
	case 0:
		return "(" + s + ")"
	case 1:
		return "£" + s
	case 2:
		return " \t" + s + " "
	case 3:
		return "+" + s
	case 4:
		return strings.TrimPrefix(s, "0")
	case 5:
		return pick(r, "1,234.565", "1,234.575", "£1,000", "0x1p4", "0x1.8p-3", "0X.8P-6", "-0x1p-7", "5.", ".5", ".005", ".015", "(£0.005)", "( 5)", "-£3.5", "(-1.005)", "0x_1p4", "0x1_0p0", "00012.5")
	case 6:
		if chance(r, 30) {
			return pick(r, "abc", "NaN", "Inf", "-infinity", "1_000", "1 2", "()", "(", "1e", "0x10", "--1", "£", " ", "1.2.3", "10000000.004", "(10000001)", "1p4")
		}
	}
	return s
}

type field struct{ key, value string }

func quoted(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// object writes the fields, now and then with other capitals, null, or the same key twice.
func object(r *rand.Rand, fields ...field) string {
	var parts []string
	for _, f := range fields {
		if f.value == "" {
			continue
		}
		key := f.key
		if chance(r, 3) {
			key = strings.ToUpper(key)
		}
		text := quoted(key) + ":" + f.value
		if chance(r, 2) {
			text += "," + quoted(f.key) + ":null"
			if f.value[0] == '[' {
				text = quoted(f.key) + ":null," + quoted(key) + ":" + f.value
			}
		}
		if chance(r, 1) && f.value[0] >= '0' && f.value[0] <= '9' {
			text = quoted(f.key) + ":" + pick(r, "1000000000", "7", "0.005", "null") + "," + text
		}
		parts = append(parts, text)
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func list(parts []string) string { return "[" + strings.Join(parts, ",") + "]" }

func date(r *rand.Rand, from, to string) string {
	a, _ := time.Parse(isoDay, from)
	b, _ := time.Parse(isoDay, to)
	return a.AddDate(0, 0, r.Intn(daysBetween(a, b)+1)).Format(isoDay)
}

func badDate(r *rand.Rand) string {
	return pick(r, "", "2011-02-29", "2011-13-01", "2011-5-3", "03.05.2011", "2011-05-03 ", "2011-04-31")
}

var names = []string{"Rope", "Deck lamp, second hand", "Ankerkette für große Schiffe, verzinkt", "日本の綱、とても長い名前のもの、二十文字以上", "", "Tar & pitch <best>", "12345678901234567890", "123456789012345678901", "x  "}

func generate(cmd string, r *rand.Rand) testCase {
	c := testCase{cmd: cmd}
	switch cmd {
	case "bill":
		c.in = makeBill(r)
	case "account":
		c.in = makeAccount(r)
	case "plan":
		c.in = makePlan(r)
	case "period":
		c.args, c.in = makePeriod(r)
	case "receipts":
		c.in = makeReceipts(r)
	case "stock":
		c.args, c.in = makeStock(r)
	}
	return c
}

func makeItem(r *rand.Rand) string {
	quantity := pick(r, "1", "1", "1", "2", "3", "4", "0.5", "0.1", "0.3", "1.5", "2.5", "10", "100", "0.145", "0.125", "7", "12", "0.001", "0.0005", "1000", "33.333")
	if chance(r, 10) {
		quantity = pick(r, "0", "0.0001", "99999.999", "0.14500000000000000000001", "1e-400", "1e-9", "1e3", "2.0005", "2.0015", "-0", "99999.9990000000000000001", "1.0005")
	}
	quantity = signed(r, 12, quantity)
	if chance(r, 1) {
		quantity = pick(r, "100000", "99999.9991", "-100000", "1e999")
	}
	discount := ""
	if chance(r, 25) {
		discount = pick(r, "10", "50", "2.5", "5", "33.3", "33.333333333333333333333", "100", "0", "12.5", "20", "37.5", "0.5", "99.999", "1e-400", "100.0000000000000000001")
		if chance(r, 2) {
			discount = pick(r, "-1", "100.01", "-0.0001")
		}
	}
	taxCode := pick(r, "S", "S", "R", "Z", "F", "", "Q", "s")
	name := names[r.Intn(len(names))]
	if chance(r, 35) {
		code := pick(r, "ROPE08", "ROPE12", "ROPE12", "CHAIN", "SCREW4", "SCREW4", "NAIL", "RIVET", "OIL", "WICK", "COAL", "COAL", "CHART", "ALMANAC", "HOIST", "VARNISH", "CLOTH", "CLOTH", "rope12", "Coal")
		if chance(r, 2) {
			code = pick(r, "ANCHOR", "", "ROPE12 ")
		}
		if chance(r, 60) {
			quantity = pick(r, "99.999", "100", "99.99999999999999999999", "100.001", "499.999", "500", "999", "999.9999", "1000", "1001", "249.9", "250", "250.1", "49.99", "50", "50.5", "10", "30", "50", "70", "90", "110", "130", "270", "1100", "5000", "-100", "-1000", "0.7", "20.6")
		}
		if chance(r, 60) {
			taxCode, name = "", ""
		}
		return object(r, field{"code", quoted(code)}, field{"name", quoted(name)}, field{"quantity", quantity},
			field{"tax", quoted(taxCode)}, field{"discount", discount})
	}
	price := written(r, amount(r, 30000))
	switch r.Intn(14) {
	case 0:
		price = pick(r, "49.99", "49.994", "49.995", "49.985", "50", "50.004", "49.9949999999999999999", "0.01", "0.005", "0.015", "0.0149", "24.995", "0")
	case 1:
		price = pick(r, "1000", "999.9999999", "999.99999999999999999", "999.999999", "2000", "1600", "10000", "9999.9999999", "20000", "16000", "1250", "12500", "1081.081081081081", "1025.641025641025641", "1052.631578947368421", "1000.2", "10000.125")
	case 2:
		price = pick(r, "0.145", "0.385", "1.005", "2.675", "1.0050000000000000000000001", "8.165")
	}
	if chance(r, 1) {
		price = "-" + price
	}
	return object(r, field{"name", quoted(name)}, field{"quantity", quantity}, field{"price", quoted(price)},
		field{"tax", quoted(taxCode)}, field{"discount", discount})
}

func makeBill(r *rand.Rand) string {
	n := 1 + r.Intn(3)
	if chance(r, 5) {
		n = r.Intn(13)
	}
	var items, returned []string
	for i := 0; i < n; i++ {
		items = append(items, makeItem(r))
	}
	if chance(r, 50) {
		for i := 1 + r.Intn(3); i > 0; i-- {
			quantity := pick(r, "", "", "1", "1", "0.5", "2", "0", "-1", "0.1", "99999", "0.333", "1.0000000000000000000001", "0.0001", "1e-9", "50")
			line := fmt.Sprint(1 + r.Intn(n+1))
			if chance(r, 8) {
				line = pick(r, "0", "-1", "99", "1.0", "1e0", "null")
			}
			returned = append(returned, object(r, field{"line", line}, field{"quantity", quantity}))
		}
	}
	day := date(r, "2007-01-01", "2013-12-31")
	if chance(r, 40) {
		day = pick(r, "2008-11-30", "2008-12-01", "2009-12-31", "2010-01-01", "2011-01-03", "2011-01-04", "1991-03-31", "1970-01-01", "2010-06-01", "2009-06-01")
	} else if chance(r, 1) {
		day = badDate(r)
	}
	currency, rate, paid := "", "", ""
	if chance(r, 45) {
		currency = pick(r, "EUR", "USD", "NOK", "JPY", "JPY", "GBP")
		if chance(r, 50) {
			rate = pick(r, "0", "0.5", "1.5", "2.5", "0.25", "0.145", "1.17", "1000", "0.01", "128.5", "130", "0.1", "1.2345678901234567890123", "3", "0.0099999999999999999999", "2e0", "12.50", "0.05")
			if chance(r, 5) {
				rate = pick(r, "0.009", "1000.1", "-1", "1e-400")
			}
		}
		if chance(r, 2) {
			currency = pick(r, "CHF", "eur")
		}
	}
	if chance(r, 50) {
		paid = written(r, signed(r, 15, amount(r, 100000)))
	} else if chance(r, 6) {
		paid = pick(r, "1000000", "9999999.99", "1,234,567.89", "2000", "101", "1,100", "21000.5")
	}
	return object(r, field{"number", quoted(pick(r, "1041", "7", ""))}, field{"date", quoted(day)},
		field{"account", quoted(pick(r, "M12", "", "K1"))}, field{"customer", quoted(pick(r, "Miller & Sons, Dover", "Çelik", ""))},
		field{"class", quoted(pick(r, "", "", "A", "B", "C", "D", "a"))}, field{"agent", quoted(pick(r, "Jones", ""))},
		field{"currency", quoted(currency)}, field{"rate", rate}, field{"collected", pick(r, "", "", "", "true", "false")},
		field{"items", list(items)}, field{"returned", list(returned)}, field{"paid", quoted(paid)})
}

func makeAccount(r *rand.Rand) string {
	n := r.Intn(6)
	if chance(r, 12) {
		n = 14 + r.Intn(35)
	}
	var entries, overdue []string
	for i := 0; i < n; i++ {
		entries = append(entries, object(r, field{"date", quoted(date(r, "2011-05-01", "2011-05-12"))},
			field{"text", quoted(pick(r, "Invoice 1041", "Your cheque, thank you", "Überweisung, vielen herzlichen Dank", ""))},
			field{"amount", signed(r, 40, amount(r, 200000))}))
	}
	day := date(r, "2008-01-01", "2025-12-31")
	if chance(r, 2) {
		day = badDate(r)
	}
	for i := r.Intn(4); i > 0; i-- {
		due := date(r, "2007-06-01", "2025-12-31")
		if t, err := time.Parse(isoDay, day); err == nil && chance(r, 75) {
			due = t.AddDate(0, 0, -r.Intn(130)).Format(isoDay)
			if chance(r, 30) {
				due = t.AddDate(0, 0, -[]int{0, 1, 2, 30, 31, 60, 61, 90, 91, 365, 730}[r.Intn(11)]).Format(isoDay)
			}
		} else if chance(r, 10) {
			due = pick(r, "1700-01-01", "0001-01-01", "0000-02-29", "1900-01-01", "9999-12-31", "2011-02-29")
		}
		owed := signed(r, 10, amount(r, 500000))
		if chance(r, 45) { // multiples of 36.5 make exact pence and halves in a few days
			owed = pick(r, "365", "36.5", "73", "730", "146", "109.5", "3650", "182.5", "1825", "7300", "14.6", "1.46", "400", "1000", "-365", "365.004", "364.995", "365.005")
		}
		overdue = append(overdue, object(r, field{"number", quoted(pick(r, "1017", "998", ""))}, field{"due", quoted(due)}, field{"amount", owed}))
	}
	return object(r, field{"account", quoted("M12")}, field{"customer", quoted(names[r.Intn(len(names))])}, field{"date", quoted(day)},
		field{"opening", signed(r, 30, amount(r, 200000))}, field{"entries", list(entries)}, field{"overdue", list(overdue)})
}

func makePlan(r *rand.Rand) string {
	months := 1 + r.Intn(36)
	owed := amount(r, 2000000)
	switch r.Intn(4) {
	case 0: // around ten pounds a month
		owed = pence(max(0, months*1000+r.Intn(9)-4))
		if months > 6 {
			owed = pence(months*100000/1025*10 + r.Intn(40) - 10)
		}
		owed += pick(r, "", "", "5", "4999999999999", "6", "99999999")
	case 1: // a charge that ends in half a penny
		owed = pence(20 + 40*(months*30+r.Intn(3000)))
	}
	m := fmt.Sprint(months)
	if chance(r, 4) {
		m = pick(r, "0", "37", "-1", "7.0", "1e1", "null", "9223372036854775808")
	}
	start := date(r, "2010-01-01", "2013-12-31")
	if chance(r, 20) {
		start = pick(r, "2011-01-31", "2012-01-31", "2011-08-31", "2011-10-31", "2012-02-29", "9999-06-30", "2010-12-31")
	} else if chance(r, 2) {
		start = badDate(r)
	}
	return object(r, field{"customer", quoted(names[r.Intn(len(names))])}, field{"amount", signed(r, 2, owed)}, field{"months", m}, field{"start", quoted(start)})
}

func makePeriod(r *rand.Rand) ([]string, string) {
	comma := func(n int) string { return strings.Replace(pence(n), ".", ",", 1) }
	var b strings.Builder
	for i := r.Intn(14); i > 0; i-- {
		number := pick(r, "10", "11", "I7", "", "10", "C10", "P7", "K1", "K2", "c1")
		day := date(r, "2011-01-01", "2011-12-31")
		if chance(r, 60) {
			day = pick(r, "2011-05-01", "2011-05-31", "2011-06-30", "2011-04-01", "2011-10-01", "2011-12-31", "2011-11-11")
		} else if chance(r, 10) {
			day = pick(r, "2010-12-31", "2011-01-03", "2011-01-04", "2010-05-05", "2012-01-01", "0000-05-01")
		}
		net := r.Intn(200000)
		switch r.Intn(8) {
		case 0:
			net = r.Intn(400)
		case 1:
			net = []int{500000, 499999, 500001, 2000000, 1999999, 2000001, 50, 150, 250, 350, 100, 300, 500, 2000010, 2000030, 100000, 99999}[r.Intn(17)]
		case 2:
			net = 50 + 100*r.Intn(500)
		}
		if chance(r, 25) {
			net = -net
		}
		tax := net / 5
		gross := net + tax
		if chance(r, 20) {
			gross += r.Intn(3) - 1
		}
		if chance(r, 1) {
			gross += 2 - 4*r.Intn(2)
		}
		n, t, g := comma(net), comma(tax), comma(gross)
		if number != "" && number[0] == 'K' && chance(r, 80) {
			n, t = "", ""
			if chance(r, 50) { // the tax in 3, 9, 15 pence is half a penny more
				g = comma((3 + 6*r.Intn(3000)) * (1 - 2*r.Intn(2)))
			}
		}
		if chance(r, 1) {
			g = pick(r, "1.00", "1,234,50", "", "10000000,01", "10000000,00", "1,e2", "+1,00", " 1,00", "nan,00", "0x1,p4", ",50", "-,50")
			if chance(r, 50) {
				n, t = g, "0,00"
			}
		}
		if chance(r, 5) && n != "" && t == "0,00" {
			t = "-0,00"
		}
		b.WriteString(strings.Join([]string{number, day, pick(r, "M12", "M13", "A1", "", "Z", "B", "C", "Übersee-Handelsgesellschaft mbH"), pick(r, "Jones", "Smith", "", "Ångström-Vandermeer-Smythe", "ada"), n, t, g}, ";"))
		b.WriteString(pick(r, "\n", "\n", "\n", "\r\n", "\n\n", "  \n"))
	}
	args := []string{"commission", pick(r, "2011-05", "2011-05", "2011-05", "2011-06", "2011-12", "2011-5", "%d")}
	switch r.Intn(3) {
	case 0:
		args = []string{"tax", pick(r, "2011-2", "2011-2", "2011-4", "2011-1", "2010-4", "x")}
	case 1:
		args = []string{"year", pick(r, "2011", "2011", "2011", "2011", "2010", "+2011", "02011", "0", "-1")}
	}
	if chance(r, 1) {
		args = [][]string{{"year", "2011x"}, {"month", "2011-05"}, {"tax"}, {}, {"year", "9223372036854775808"}, {"year", "2_011"}}[r.Intn(6)]
	}
	return args, b.String()
}

func makeReceipts(r *rand.Rand) string {
	type invoice struct{ number, pence int }
	var invoices []invoice
	var b strings.Builder
	for i := r.Intn(7); i > 0; i-- {
		v := invoice{1000 + r.Intn(12), 1 + r.Intn(60000)}
		if chance(r, 25) {
			v.pence = 1 + r.Intn(12)
		}
		text := pence(v.pence)
		switch r.Intn(10) {
		case 0:
			text = pence(v.pence-1) + "5"
		case 1:
			text = written(r, amount(r, 10000))
		case 2:
			text = "-" + text
		case 3:
			text += pick(r, "4999999999", "2", "5")
		}
		day := date(r, "2011-04-01", "2011-04-06")
		if chance(r, 1) {
			day = badDate(r)
		}
		fmt.Fprintf(&b, "%d;%s;%s;%s\n", v.number, pick(r, "M12", "M12", "M13", "A1"), day, text)
		if chance(r, 5) {
			b.WriteString("  \n")
		}
		invoices = append(invoices, v)
	}
	if !chance(r, 1) {
		b.WriteString("HDR HARBOUR   110531\n")
	}
	count, sum := 0, 0
	for i := r.Intn(7); i > 0; i-- {
		n, text := r.Intn(40000), pick(r, "MILLER", "", "RENT", "INV 9999", "Überweisung")
		if len(invoices) > 0 && chance(r, 85) {
			v := invoices[r.Intn(len(invoices))]
			n = max(0, v.pence+[]int{0, 0, 0, 0, 1, -1, 5, -5, 6, -6, 4, -4, 100, -100, 5000, 50000, -v.pence, -v.pence / 2}[r.Intn(18)])
			if chance(r, 75) {
				text = fmt.Sprintf(pick(r, "INV %d MILLER", "%d", "RE:%d/THANKS", "INV.%d,", "INV%d", "9999 %d"), v.number)
			}
		}
		letter := "C"
		if chance(r, 12) {
			letter = "D"
		}
		if letter == "C" {
			sum += n
		} else {
			sum -= n
		}
		count++
		day := fmt.Sprintf("1105%02d", 1+r.Intn(31))
		if chance(r, 1) {
			day = pick(r, "110532", "000229", "110229", "+50101", "-50101", "990101", "11 501")
		}
		fmt.Fprintf(&b, "%s %s %011d %s\n", day, letter, n, text)
	}
	letter := "C"
	if sum < 0 || sum == 0 && chance(r, 30) {
		letter, sum = "D", -sum
	}
	if chance(r, 2) {
		sum++
	}
	if chance(r, 2) {
		count++
	}
	fmt.Fprintf(&b, "TRL %05d %s %011d", count, letter, sum)
	b.WriteString(pick(r, "\n", "\n", "\n", "", "\nand more\n"))
	if chance(r, 1) {
		b.WriteString(" ")
	}
	if chance(r, 15) {
		return strings.ReplaceAll(b.String(), "\n", "\r\n")
	}
	return b.String()
}

func makeStock(r *rand.Rand) ([]string, string) {
	day := pick(r, "2011-12-31", "2011-12-31", "2012-02-29", "2012-03-01", "2010-06-30")
	if chance(r, 1) {
		day = badDate(r)
	}
	today, _ := time.Parse(isoDay, day)
	var b strings.Builder
	line := func(f ...string) { b.WriteString(strings.Join(f, ";") + pick(r, "\n", "\n", "\n", "\r\n", " \n\n")) }
	for i := r.Intn(5); i > 0; i-- {
		code := pick(r, "ROPE12", "OIL", "Z", "Größenangabe-Nr", "a")
		delivered := 0 // thousandths
		for j := 1 + r.Intn(4); j > 0; j-- {
			n := r.Intn(20) * 1000
			if chance(r, 30) {
				n = r.Intn(20000)
			}
			delivered += n
			came := date(r, "2006-01-01", "2011-12-31")
			if day != "" && chance(r, 40) {
				came = today.AddDate(-pickInt(r, 2, 4, 4, 2, 0), 0, r.Intn(3)-1).Format(isoDay)
			} else if chance(r, 10) {
				came = pick(r, "2008-02-29", "2010-02-28", "2008-02-28")
			}
			cost := signed(r, 8, amount(r, 3000))
			if chance(r, 25) {
				cost = pick(r, "0.6425", "1.9275", "0.008", "0.024", "0.00575", "0.01725", "0.04375", "0.13125", "0.05", "0.15", "0.25", "0.35", "1.95", "0.335")
			}
			line("D", code, names[r.Intn(len(names))], came, fmt.Sprintf("%d.%03d", n/1000, n%1000), written(r, cost), pick(r, "GBP", "", "EUR", "USD", "NOK", "JPY"))
		}
		if chance(r, 90) {
			count := fmt.Sprintf("%d.%03d", delivered/1000, delivered%1000)
			switch r.Intn(6) {
			case 0:
				count = fmt.Sprintf("%d.%03d", delivered/2000, r.Intn(1000))
			case 1:
				count += pick(r, "1", "4", "5", "4999", "51", "00000000000000000001")
			case 2:
				count = pick(r, "1", "2", "3", "5", "0.5", "0.1", "0", "0.0004", "0.0005", "0.0006", "0.0015")
			case 3:
				count = pick(r, "1000", "-0", "1e-400", "0x1p4", "1e2", "+5", "2.0005", "1000000")
			}
			if chance(r, 1) {
				count = pick(r, "-1", "1000000.1", "nan", "", "abc", " 1")
			}
			line("C", code, count)
		}
	}
	if chance(r, 1) {
		line(pick(r, "C;NOBODY;1", "D;X", "X", "D;A;B;2011-01-01;1;1;CHF", "D;A;B;2011-01-01;1;1;eur", "D;A;B;2011-01-01;1;10000000.004;GBP"))
	}
	return []string{day}, b.String()
}

func pickInt(r *rand.Rand, from ...int) int { return from[r.Intn(len(from))] }
