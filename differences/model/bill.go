package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

const isoDay = "2006-01-02"

type orderItem struct {
	Code, Name, Price, Tax string
	Quantity, Discount     Num
}

type order struct {
	Number, Date, Account, Customer, Class, Agent, Currency, Paid string

	Rate      Num
	Collected bool
	Items     []orderItem
	Returned  []struct {
		Line     int
		Quantity Num
	}
}

type listRow struct{ code, name, from, price, per, tax string }

var priceList = []listRow{
	{"ROPE08", "Rope, 8 mm", "0", "1.85", "1", "S"},
	{"ROPE12", "Rope, 12 mm", "0", "3.20", "1", "S"},
	{"ROPE12", "Rope, 12 mm", "100", "2.95", "1", "S"},
	{"ROPE12", "Rope, 12 mm", "500", "2.725", "1", "S"},
	{"CHAIN", "Anchor chain, metre", "0", "14.60", "1", "S"},
	{"SCREW4", "Brass screw, 4 mm", "0", "1.85", "100", "S"},
	{"SCREW4", "Brass screw, 4 mm", "1000", "16.50", "1000", "S"},
	{"NAIL", "Copper nail", "0", "4.75", "1000", "S"},
	{"RIVET", "Copper rivet", "0", "3.60", "100", "S"},
	{"OIL", "Lamp oil, litre", "0", "7.95", "1", "R"},
	{"WICK", "Lamp wick", "0", "12.40", "100", "R"},
	{"COAL", "Steam coal, kilo", "0", "0.385", "1", "R"},
	{"COAL", "Steam coal, kilo", "250", "0.3625", "1", "R"},
	{"CHART", "Sea chart", "0", "12.60", "1", "Z"},
	{"ALMANAC", "Nautical almanac", "0", "24.00", "1", "Z"},
	{"HOIST", "Hire of a hoist, hour", "0", "18.50", "1", "F"},
	{"VARNISH", "Boat varnish, litre", "0", "21.35", "1", "S"},
	{"CLOTH", "Sail cloth, metre", "0", "8.80", "1", "S"},
	{"CLOTH", "Sail cloth, metre", "50", "8.15", "1", "S"},
}

// findPrice relies on the rows of an article being sorted by quantity; the first row
// also holds for corrections below zero.
func findPrice(code string, quantity rat) *listRow {
	var hit *listRow
	for i := range priceList {
		row := &priceList[i]
		if row.code == strings.ToUpper(code) && (hit == nil || !less(quantity, q(row.from))) {
			hit = row
		}
	}
	return hit
}

func taxRate(code string, day time.Time) rat {
	switch code {
	case "R":
		return q("0.05")
	case "Z":
		return zero
	case "F":
		return q("0.125")
	}
	switch d := day.Format(isoDay); {
	case d >= "2011-01-04":
		return q("0.2")
	case d >= "2010-01-01":
		return q("0.175")
	case d >= "2008-12-01":
		return q("0.15")
	}
	return q("0.175")
}

var classOff = map[string]string{"A": "7.5", "B": "5", "C": "2.5"}

var houseRate = map[string]string{"EUR": "1.15", "USD": "1.6", "NOK": "8.75", "JPY": "128.5"}

// foreignRate gives nil for pounds.
func foreignRate(code string, today Num) (*Num, error) {
	if code == "" || code == "GBP" {
		return nil, nil
	}
	text, ok := houseRate[code]
	if !ok {
		return nil, errBad
	}
	n, _ := number(text)
	if today.f != 0 {
		n = today
	}
	if n.f < 0.01 || n.f > 1000 {
		return nil, errBad
	}
	return &n, nil
}

type billLine struct {
	name     string
	quantity Num
	rate     rat
	net, tax rat
}

func billOne(it orderItem, class string, day time.Time) (billLine, error) {
	l := billLine{name: it.Name, quantity: it.Quantity}
	if math.Abs(it.Quantity.f) > 99999.999 || it.Discount.f < 0 || it.Discount.f > 100 {
		return l, errBad
	}
	code := it.Tax
	var a rat
	if it.Price != "" {
		price, err := moneyText(it.Price)
		if err != nil || price.f < 0 {
			return l, errBad
		}
		a = mul(price.r, it.Quantity.val())
	} else {
		row := findPrice(it.Code, it.Quantity.val())
		if row == nil {
			return l, errBad
		}
		a = quo(mul(q(row.price), it.Quantity.val()), q(row.per))
		if l.name == "" {
			l.name = row.name
		}
		if code == "" {
			code = row.tax
		}
	}
	a = percentOff(a, it.Discount.val())
	if p, ok := classOff[class]; ok {
		a = percentOff(a, q(p))
	}
	if reached(a, q("10000")) {
		a = percentOff(a, q("4"))
	} else if reached(a, q("1000")) {
		a = percentOff(a, q("2.5"))
	}
	l.rate = taxRate(code, day)
	l.net = pennies(a)
	l.tax = pennies(mul(l.net, l.rate))
	return l, nil
}

func modelBill(_ []string, in string) (string, error) {
	var o order
	if err := json.NewDecoder(strings.NewReader(in)).Decode(&o); err != nil {
		return "", errBad
	}
	day, err := time.Parse(isoDay, o.Date)
	if err != nil {
		return "", errBad
	}
	net, tax := zero, zero
	var lines []billLine
	for _, it := range o.Items {
		l, err := billOne(it, o.Class, day)
		if err != nil {
			return "", err
		}
		lines = append(lines, l)
		net, tax = add(net, l.net), add(tax, l.tax)
	}
	paid := zero
	if o.Paid != "" {
		n, err := moneyText(o.Paid)
		if err != nil {
			return "", err
		}
		paid = pennies(n.r)
	}
	rate, err := foreignRate(o.Currency, o.Rate)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	money := func(left string, amounts ...rat) {
		b.WriteString(left)
		for i, a := range amounts {
			if i > 0 {
				b.WriteString(" ")
			}
			fmt.Fprintf(&b, "%12s", show(a))
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "%-24s%-24sInvoice %s\n%s\n\n", "HARBOUR SUPPLIES", day.Format("2 January 2006"), o.Number, o.Customer)
	for i, l := range lines {
		money(fmt.Sprintf("%2d %-20.20s %9.3f ", i+1, l.name, l.quantity.f), l.net, l.tax)
	}
	if !o.Collected && reached(net, cent) && !reached(net, whole(50)) {
		carriage := q("4.95")
		carriageTax := pennies(mul(carriage, taxRate("S", day)))
		money(fmt.Sprintf("%-34s", "   Carriage"), carriage, carriageTax)
		net, tax = add(net, carriage), add(tax, carriageTax)
	}
	money(fmt.Sprintf("%-34s", ""), net, tax)
	gross := add(net, tax)
	money(fmt.Sprintf("%-47s", "TOTAL"), gross)

	backNet, backTax, came := zero, zero, 0
	for _, r := range o.Returned {
		if r.Line < 1 || r.Line > len(lines) || lines[r.Line-1].quantity.val().Sign() <= 0 {
			continue
		}
		l := lines[r.Line-1]
		back := r.Quantity
		if back.val().Sign() <= 0 || less(l.quantity.val(), back.val()) {
			back = l.quantity
		}
		n := pennies(quo(mul(l.net, back.val()), l.quantity.val()))
		t := pennies(mul(n, l.rate))
		money(fmt.Sprintf("RETURNED %-27.27s %9.3f ", l.name, back.f), neg(add(n, t)))
		backNet, backTax = add(backNet, n), add(backTax, t)
		came++
	}
	backGross := add(backNet, backTax)
	money(fmt.Sprintf("%-47s", "PAID"), paid)
	due := sub(sub(gross, backGross), paid)
	if due.Sign() < 0 && !nothing(due) {
		money(fmt.Sprintf("%-47s", "WE OWE YOU"), neg(due))
		b.WriteString("Cheque: " + chequeWords(neg(due)) + "\n")
	} else {
		money(fmt.Sprintf("%-47s", "PLEASE PAY"), due)
		if rate != nil {
			unit, digits := cent, 2
			if o.Currency == "JPY" {
				unit, digits = one, 0
			}
			text := decimals(roundTo(mul(due, rate.r), unit), digits)
			if strings.Trim(text, "-0.") == "" {
				text = strings.TrimPrefix(text, "-")
			}
			fmt.Fprintf(&b, "%-47s%12s\n", fmt.Sprintf("OR IN %s, AT %v", o.Currency, rate.f), separators(text))
		}
	}

	comma := func(a rat) string { return strings.Replace(decimals(a, 2), ".", ",", 1) }
	fmt.Fprintf(&b, "\n%s;%s;%s;%s;%s;%s;%s\n", o.Number, o.Date, o.Account, o.Agent, comma(net), comma(tax), comma(gross))
	if came > 0 {
		// The original turns the sign of a floating point zero, which prints its minus.
		minus := func(a rat) string {
			if a.Sign() == 0 {
				return "-0,00"
			}
			return comma(neg(a))
		}
		fmt.Fprintf(&b, "C%s;%s;%s;%s;%s;%s;%s\n", o.Number, o.Date, o.Account, o.Agent, minus(backNet), minus(backTax), minus(backGross))
	}
	return b.String(), nil
}

var small = strings.Fields("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen")
var tens = strings.Fields("twenty thirty forty fifty sixty seventy eighty ninety")

func chequeWords(a rat) string {
	pence := nearest(quo(a, cent)).Int64() // whole already, but for -legacy
	pounds := int(pence / 100)
	if pounds > 999999 {
		return "BY BANK TRANSFER"
	}
	unit := "pounds"
	if pounds == 1 {
		unit = "pound"
	}
	return fmt.Sprintf("%s %s and %02d pence", inWords(pounds), unit, pence%100)
}

func inWords(n int) string {
	switch {
	case n < 20:
		return small[n]
	case n < 100:
		if n%10 == 0 {
			return tens[n/10-2]
		}
		return tens[n/10-2] + "-" + small[n%10]
	}
	size, name := 100, " hundred"
	if n >= 1000 {
		size, name = 1000, " thousand"
	}
	text := inWords(n/size) + name
	switch rest := n % size; {
	case rest == 0:
		return text
	case rest < 100:
		return text + " and " + inWords(rest)
	default:
		return text + " " + inWords(rest)
	}
}
