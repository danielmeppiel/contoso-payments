package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

type delivery struct {
	day            time.Time
	quantity, cost rat
	rate           *Num
}

type goods struct {
	code, name string
	in         []delivery
	counted    *Num
}

func stockQuantity(s string) (Num, error) {
	n, err := number(s)
	if err != nil || !(n.f >= 0 && n.f <= 1e6) {
		return n, errBad
	}
	return n, nil
}

func modelStock(args []string, in string) (string, error) {
	if len(args) != 1 {
		return "", errBad
	}
	day, err := time.Parse(isoDay, args[0])
	if err != nil {
		return "", errBad
	}
	lines, err := textLines(in)
	if err != nil {
		return "", err
	}
	var all []*goods
	find := func(code string) *goods {
		for _, g := range all {
			if g.code == code {
				return g
			}
		}
		return nil
	}
	for _, text := range lines {
		f := strings.Split(text, ";")
		switch {
		case len(f) == 7 && f[0] == "D":
			var d delivery
			if d.day, err = time.Parse(isoDay, f[3]); err != nil {
				return "", errBad
			}
			n, err := stockQuantity(f[4])
			if err != nil {
				return "", err
			}
			cost, err := moneyText(f[5])
			if err != nil {
				return "", err
			}
			if d.rate, err = foreignRate(f[6], Num{}); err != nil {
				return "", err
			}
			d.quantity, d.cost = n.r, cost.r
			g := find(f[1])
			if g == nil {
				g = &goods{code: f[1], name: f[2]}
				all = append(all, g)
			}
			g.in = append(g.in, d)
		case len(f) == 3 && f[0] == "C":
			g := find(f[1])
			n, err := stockQuantity(f[2])
			if g == nil || err != nil {
				return "", errBad
			}
			g.counted = &n
		default:
			return "", errBad
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].code < all[j].code })
	out := "STOCK ON " + strings.ToUpper(day.Format("2 January 2006")) + "\n\n"
	total := zero
	for _, g := range all {
		if g.counted == nil {
			out += fmt.Sprintf("%-10.10s%-24.24s NOT COUNTED\n", g.code, g.name)
			continue
		}
		value, short := g.worth(day)
		star := ""
		if short {
			star = " *"
		}
		out += fmt.Sprintf("%-10.10s%-24.24s%12.3f%14s%s\n", g.code, g.name, g.counted.f, show(value), star)
		total = add(total, value)
	}
	return out + fmt.Sprintf("%-46s%14s\n", "TOTAL", show(total)), nil
}

func (g *goods) worth(day time.Time) (rat, bool) {
	sort.SliceStable(g.in, func(i, j int) bool { return g.in[i].day.Before(g.in[j].day) })
	least := zero
	if legacy {
		least = q("0.0005")
	}
	value, left := zero, g.counted.r
	take := func(d delivery, n rat) {
		x := mul(d.cost, n)
		if d.rate != nil {
			x = quo(x, d.rate.r)
		}
		value, left = add(value, x), sub(left, n)
	}
	for i := len(g.in) - 1; i >= 0 && less(least, left); i-- {
		n := left
		if less(g.in[i].quantity, n) {
			n = g.in[i].quantity
		}
		take(g.in[i], n)
	}
	short := less(least, left)
	if short {
		take(g.in[0], left)
	}
	latest := g.in[len(g.in)-1].day
	if latest.AddDate(4, 0, 0).Before(day) {
		value = mul(value, q("0.1"))
	} else if latest.AddDate(2, 0, 0).Before(day) {
		value = mul(value, q("0.5"))
	}
	return pennies(value), short
}

type openInvoice struct {
	number, account string
	day             time.Time
	left            rat
}

type payment struct {
	day    time.Time
	amount rat
	text   string
}

func bankAmount(s string) (rat, error) {
	if len(s) != 13 || (s[:2] != "C " && s[:2] != "D ") {
		return nil, errBad
	}
	n, err := strconv.ParseUint(s[2:], 10, 63)
	if err != nil {
		return nil, errBad
	}
	a := mul(whole(int(n)), cent)
	if s[0] == 'D' {
		a = neg(a)
	}
	return a, nil
}

func readBank(lines []string) ([]payment, error) {
	var list []payment
	sum := zero
	for _, t := range lines {
		if strings.HasPrefix(t, "TRL ") {
			if len(t) != 23 {
				return nil, errBad
			}
			n, err := strconv.Atoi(t[4:9])
			want, err2 := bankAmount(t[10:])
			if err != nil || err2 != nil || n != len(list) || sum.Cmp(want) != 0 {
				return nil, errBad
			}
			return list, nil
		}
		if len(t) < 20 {
			return nil, errBad
		}
		day, err := time.Parse("060102", t[:6])
		a, err2 := bankAmount(t[7:20])
		if err != nil || err2 != nil {
			return nil, errBad
		}
		list = append(list, payment{day, a, strings.TrimSpace(t[20:])})
		sum = add(sum, a)
	}
	return nil, errBad
}

func modelReceipts(_ []string, in string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(in, "\r\n", "\n"), "\n")
	split := 0
	for split < len(lines) && !strings.HasPrefix(lines[split], "HDR ") {
		split++
	}
	if split == len(lines) {
		return "", errBad
	}
	var open []*openInvoice
	for _, t := range lines[:split] {
		if strings.TrimSpace(t) == "" {
			continue
		}
		f := strings.Split(t, ";")
		if len(f) != 4 {
			return "", errBad
		}
		day, err := time.Parse(isoDay, f[2])
		n, err2 := moneyText(f[3])
		if err != nil || err2 != nil {
			return "", errBad
		}
		open = append(open, &openInvoice{f[0], f[1], day, pennies(n.r)})
	}
	sort.SliceStable(open, func(i, j int) bool { return open[i].day.Before(open[j].day) })
	payments, err := readBank(lines[split+1:])
	if err != nil {
		return "", err
	}

	var log strings.Builder
	received, matched, unknown, onAccount, paidOut, writtenOff := zero, zero, zero, zero, zero, zero
	for _, p := range payments {
		note := func(a rat, what string) {
			fmt.Fprintf(&log, "%-8s%12s  %s\n", p.day.Format("02 Jan"), show(a), what)
		}
		if p.amount.Sign() < 0 {
			paidOut = sub(paidOut, p.amount)
			note(p.amount, "PAID OUT: "+p.text)
			continue
		}
		received = add(received, p.amount)
		first := payFor(open, p)
		if first == nil {
			unknown = add(unknown, p.amount)
			note(p.amount, "UNKNOWN: "+p.text)
			continue
		}
		rest := p.amount
		settle := func(o *openInvoice) {
			missing := sub(o.left, rest)
			f, _ := missing.Float64()
			switch {
			case math.Abs(f) < 0.055: // five pence; whole pennies never come near this limit
				note(rest, o.number+" PAID")
				if !nothing(missing) {
					note(missing, o.number+" WRITTEN OFF")
				}
				writtenOff, matched = add(writtenOff, missing), add(matched, rest)
				o.left, rest = zero, zero
			case missing.Sign() > 0:
				note(rest, o.number+" PART PAID")
				matched = add(matched, rest)
				o.left, rest = missing, zero
			default:
				note(o.left, o.number+" PAID")
				matched = add(matched, o.left)
				o.left, rest = zero, neg(missing)
			}
		}
		settle(first)
		for _, o := range open {
			if nothing(rest) {
				break
			}
			if o.account == first.account && !nothing(o.left) {
				settle(o)
			}
		}
		if !nothing(rest) {
			onAccount = add(onAccount, rest)
			note(rest, "ON ACCOUNT "+first.account)
		}
	}
	out := log.String() + "\nSTILL OPEN\n"
	missing := zero
	for _, o := range open {
		if !nothing(o.left) {
			missing = add(missing, o.left)
			out += fmt.Sprintf("%-10s%-10s%-12s%12s\n", o.number, o.account, o.day.Format(isoDay), show(o.left))
		}
	}
	out += "\n"
	for _, t := range []struct {
		label string
		a     rat
	}{{"RECEIVED", received}, {"MATCHED", matched}, {"ON ACCOUNT", onAccount}, {"UNKNOWN", unknown},
		{"WRITTEN OFF", writtenOff}, {"PAID OUT", paidOut}, {"OPEN", missing}} {
		out += fmt.Sprintf("%-32s%12s\n", t.label, show(t.a))
	}
	return out, nil
}

func payFor(open []*openInvoice, p payment) *openInvoice {
	words := strings.FieldsFunc(p.text, func(r rune) bool {
		return r == ' ' || r == ',' || r == '/' || r == '.' || r == ':'
	})
	for _, word := range words {
		for _, o := range open {
			if o.number == word && !nothing(o.left) {
				return o
			}
		}
	}
	for _, o := range open {
		if !nothing(o.left) && nothing(sub(o.left, p.amount)) {
			return o
		}
	}
	return nil
}
