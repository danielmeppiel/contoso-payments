package main

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ledgerRow struct {
	kind, account, agent string
	day                  time.Time
	net, tax             rat
}

func ledgerAmount(s string) (rat, error) {
	if len(s) < 4 || s[len(s)-3] != ',' {
		return nil, errBad
	}
	n, err := number(strings.Replace(s, ",", ".", 1))
	if err != nil || !n.sane() {
		return nil, errBad
	}
	if !mul(n.r, hundred).IsInt() {
		panic("oracle: parts of a penny in the ledger: " + s)
	}
	return n.r, nil
}

// textLines are the trimmed lines that aren't empty.
func textLines(in string) ([]string, error) {
	var out []string
	s := bufio.NewScanner(strings.NewReader(in))
	for s.Scan() {
		if t := strings.TrimSpace(s.Text()); t != "" {
			out = append(out, t)
		}
	}
	if s.Err() != nil {
		return nil, errBad
	}
	return out, nil
}

func readLedger(in string) ([]ledgerRow, error) {
	lines, err := textLines(in)
	if err != nil {
		return nil, err
	}
	var rows []ledgerRow
	for _, text := range lines {
		f := strings.Split(text, ";")
		if len(f) != 7 {
			return nil, errBad
		}
		r := ledgerRow{kind: "I", account: f[2], agent: f[3]}
		if f[0] != "" && strings.IndexByte("CPK", f[0][0]) >= 0 {
			r.kind = f[0][:1]
		}
		if r.day, err = time.Parse(isoDay, f[1]); err != nil {
			return nil, errBad
		}
		gross, err := ledgerAmount(f[6])
		if err != nil {
			return nil, err
		}
		if r.kind == "K" && f[4] == "" && f[5] == "" {
			rate := taxRate("S", r.day)
			r.tax = pennies(quo(mul(gross, rate), add(one, rate)))
			r.net = sub(gross, r.tax)
		} else {
			if r.net, err = ledgerAmount(f[4]); err != nil {
				return nil, err
			}
			if r.tax, err = ledgerAmount(f[5]); err != nil {
				return nil, err
			}
			out := sub(add(r.net, r.tax), gross)
			if less(cent, out) || less(out, neg(cent)) {
				return nil, errBad
			}
		}
		rows = append(rows, r)
	}
	return rows, nil
}

func modelPeriod(args []string, in string) (string, error) {
	if len(args) != 2 {
		return "", errBad
	}
	rows, err := readLedger(in)
	if err != nil {
		return "", err
	}
	switch args[0] {
	case "commission":
		return commissionReport(rows, args[1]), nil
	case "tax":
		return taxReport(rows, args[1]), nil
	case "year":
		year, err := strconv.Atoi(args[1])
		if err != nil {
			return "", errBad
		}
		return yearReport(rows, year), nil
	}
	return "", errBad
}

func earned(sales rat) rat {
	low, middle := q("5000"), q("20000")
	var x rat
	switch {
	case !less(low, sales):
		x = mul(sales, q("0.03"))
	case !less(middle, sales):
		x = add(q("150"), mul(sub(sales, low), q("0.04")))
	default:
		x = add(q("750"), mul(sub(sales, middle), q("0.05")))
	}
	return pennies(x)
}

func commissionReport(rows []ledgerRow, month string) string {
	sales := map[string]rat{}
	for _, r := range rows {
		if r.agent != "" && r.day.Format("2006-01") == month && (r.kind == "I" || r.kind == "C") {
			if sales[r.agent] == nil {
				sales[r.agent] = zero
			}
			sales[r.agent] = add(sales[r.agent], r.net)
		}
	}
	names := make([]string, 0, len(sales))
	for n := range sales {
		names = append(names, n)
	}
	sort.Strings(names)
	out := fmt.Sprintf("COMMISSION %s\n\n%-20s%14s%14s\n", month, "AGENT", "SALES", "COMMISSION")
	total, cost := zero, zero
	for _, n := range names {
		c := earned(sales[n])
		out += fmt.Sprintf("%-20.20s%14s%14s\n", n, show(sales[n]), show(c))
		total, cost = add(total, sales[n]), add(cost, c)
	}
	return out + fmt.Sprintf("%-20s%14s%14s\n", "TOTAL", show(total), show(cost))
}

func taxReport(rows []ledgerRow, quarter string) string {
	box1, box4, box6, box7 := zero, zero, zero, zero
	for _, r := range rows {
		if fmt.Sprintf("%d-%d", r.day.Year(), (int(r.day.Month())-1)/3+1) != quarter {
			continue
		}
		if r.kind == "P" {
			box4, box7 = add(box4, r.tax), add(box7, r.net)
		} else {
			box1, box6 = add(box1, r.tax), add(box6, r.net)
		}
	}
	pounds := func(a rat) string {
		if legacy {
			a = add(a, q("0.0001"))
		}
		return floorInt(a).String() + ".00"
	}
	label, pay := "To pay", sub(box1, box4)
	if pay.Sign() < 0 && !nothing(pay) {
		label, pay = "To be repaid to us", neg(pay)
	}
	out := "TAX RETURN " + quarter + "\n\n"
	for _, l := range [][3]string{
		{"1", "Tax due on sales", show(box1)},
		{"4", "Tax reclaimed on purchases", show(box4)},
		{"5", label, show(pay)},
		{"6", "Sales without tax, whole pounds", pounds(box6)},
		{"7", "Purchases without tax, whole pounds", pounds(box7)},
	} {
		out += fmt.Sprintf("%s  %-36s%14s\n", l[0], l[1], l[2])
	}
	return out
}

func brackets(a rat) string {
	if a.Sign() < 0 && !nothing(a) {
		return "(" + show(neg(a)) + ")"
	}
	return show(a) + " "
}

func yearReport(rows []ledgerRow, year int) string {
	type box = [3]rat // sales, tax, purchases
	empty := box{zero, zero, zero}
	plus := func(a, b box) box { return box{add(a[0], b[0]), add(a[1], b[1]), add(a[2], b[2])} }
	bigger := func(a, b rat) bool { return less(b, a) && !nothing(sub(a, b)) }
	var months [12]box
	for i := range months {
		months[i] = empty
	}
	customers := map[string]rat{}
	invoices, invoiced := 0, zero
	for _, r := range rows {
		if r.day.Year() != year {
			continue
		}
		m := &months[r.day.Month()-1]
		if r.kind == "P" {
			*m = plus(*m, box{zero, neg(r.tax), r.net})
			continue
		}
		*m = plus(*m, box{r.net, r.tax, zero})
		if r.account != "" {
			if customers[r.account] == nil {
				customers[r.account] = zero
			}
			customers[r.account] = add(customers[r.account], r.net)
		}
		if r.kind == "I" {
			invoices++
			invoiced = add(invoiced, r.net)
		}
	}
	var b strings.Builder
	row := func(label string, x box) {
		fmt.Fprintf(&b, "%-12s%15s%15s%15s\n", label, brackets(x[0]), brackets(x[1]), brackets(x[2]))
	}
	fmt.Fprintf(&b, "YEAR %d\n\n%12s%15s%15s%15s\n", year, "", "SALES ", "TAX ", "PURCHASES ")
	all, last, best := empty, empty, 0
	for i, m := range months {
		row(time.Month(i+1).String(), m)
		if bigger(m[0], months[best][0]) {
			best = i
		}
		if i%3 == 2 {
			last = plus(plus(months[i-2], months[i-1]), m)
			row("  Quarter "+strconv.Itoa(i/3+1), last)
			all = plus(all, last)
		}
	}
	row("TOTAL", all)
	b.WriteString("\n")
	line := func(label, value string) { fmt.Fprintf(&b, "%-27s%15s\n", label, value) }
	line("Sales less purchases", brackets(sub(all[0], all[2])))
	if invoices > 0 {
		line(fmt.Sprintf("Average of %d invoices", invoices), brackets(pennies(quo(invoiced, whole(invoices)))))
	}
	line("Reserve for returns", brackets(pennies(mul(last[0], q("0.015")))))
	line("Best month", time.Month(best+1).String()+" ")
	b.WriteString("\nBEST CUSTOMERS\n")
	var names []string
	for n := range customers {
		names = append(names, n)
	}
	sort.Strings(names)
	sort.SliceStable(names, func(i, j int) bool { return bigger(customers[names[i]], customers[names[j]]) })
	for i, n := range names {
		if i == 5 {
			break
		}
		fmt.Fprintf(&b, "%d  %-24.24s%15s\n", i+1, n, brackets(customers[n]))
	}
	return b.String()
}
