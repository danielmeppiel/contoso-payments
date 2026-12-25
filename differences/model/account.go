package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"
)

type account struct {
	Account, Customer, Date string

	Opening Num
	Entries []struct {
		Date, Text string
		Amount     Num
	}
	Overdue []struct {
		Number, Due string
		Amount      Num
	}
}

var bankRates = []struct{ from, percent string }{
	{"2008-07-01", "13"}, {"2009-01-01", "10"}, {"2009-07-01", "8.5"}, {"2017-01-01", "8.25"},
	{"2018-01-01", "8.5"}, {"2019-01-01", "8.75"}, {"2020-07-01", "8.1"}, {"2022-07-01", "9.25"},
	{"2023-01-01", "11.5"}, {"2023-07-01", "13"},
}

func daysBetween(a, b time.Time) int { return int((b.Unix() - a.Unix()) / 86400) }

// lateDays never gives more than 106751 days: longer doesn't fit into a time.Duration,
// and the original prints and charges just that many.
func lateDays(due, until time.Time) int {
	return max(0, min(106751, daysBetween(due, until)))
}

func lateCharge(a rat, due time.Time, days int) rat {
	if a.Sign() <= 0 {
		return zero
	}
	percentDays := new(big.Rat)
	for i, r := range bankRates {
		// Days count from 1, the day after the due day. The rate covers from..to-1.
		from, to := 1, days+1
		if i > 0 {
			start, _ := time.Parse(isoDay, r.from)
			from = max(from, daysBetween(due, start))
		}
		if i+1 < len(bankRates) {
			end, _ := time.Parse(isoDay, bankRates[i+1].from)
			to = min(to, daysBetween(due, end))
		}
		if to > from {
			percentDays.Add(percentDays, mul(q(r.percent), whole(to-from)))
		}
	}
	return pennies(quo(mul(a, percentDays), whole(36500)))
}

func modelAccount(_ []string, in string) (string, error) {
	var a account
	if json.NewDecoder(strings.NewReader(in)).Decode(&a) != nil {
		return "", errBad
	}
	day, err := time.Parse(isoDay, a.Date)
	if err != nil || !a.Opening.sane() {
		return "", errBad
	}
	var b strings.Builder
	broad := func(label string, x rat) { fmt.Fprintf(&b, "%11s%-48s%13s\n", "", label, show(x)) }
	head := func(page int) {
		fmt.Fprintf(&b, "%-24s%-24sPage %d\n%s  %s\n\n", "HARBOUR SUPPLIES", day.Format("2 January 2006"), page, a.Account, a.Customer)
		fmt.Fprintf(&b, "%-35s%12s%12s%13s\n", "DATE", "YOU OWE", "YOU PAID", "BALANCE")
	}
	balance := pennies(a.Opening.val())
	head(1)
	broad("OPENING BALANCE", balance)
	sort.SliceStable(a.Entries, func(i, j int) bool { return a.Entries[i].Date < a.Entries[j].Date })
	for i, e := range a.Entries {
		if !e.Amount.sane() {
			return "", errBad
		}
		if i > 0 && i%15 == 0 {
			broad("CARRIED FORWARD", balance)
			b.WriteString("\f")
			head(i/15 + 1)
			broad("BROUGHT FORWARD", balance)
		}
		x := pennies(e.Amount.val())
		balance = add(balance, x)
		owe, paid := show(x), ""
		if x.Sign() < 0 {
			owe, paid = "", show(neg(x))
		}
		fmt.Fprintf(&b, "%-11s%-24.24s%12s%12s%13s\n", e.Date, e.Text, owe, paid, show(balance))
	}
	debts := [4]rat{zero, zero, zero, zero}
	for _, o := range a.Overdue {
		due, err := time.Parse(isoDay, o.Due)
		if err != nil || !o.Amount.sane() {
			return "", errBad
		}
		days := lateDays(due, day)
		if days == 0 {
			continue
		}
		x := pennies(o.Amount.val())
		charge := lateCharge(x, due, days)
		balance = add(balance, charge)
		broad(fmt.Sprintf("INTEREST ON %s, %s, %d DAYS", o.Number, show(x), days), charge)
		age := min((days-1)/30, 3)
		debts[age] = add(debts[age], x)
	}
	if len(a.Overdue) > 0 {
		fmt.Fprintf(&b, "\n%-12s%15s%15s%15s%15s\n%12s", "DAYS LATE", "1-30", "31-60", "61-90", "OVER 90", "")
		for _, d := range debts {
			fmt.Fprintf(&b, "%15s", show(d))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	if balance.Sign() < 0 && !nothing(balance) {
		broad("IN YOUR FAVOUR", neg(balance))
	} else {
		broad("PLEASE PAY", balance)
	}
	return b.String(), nil
}

func modelPlan(_ []string, in string) (string, error) {
	var r struct {
		Customer, Start string
		Amount          Num
		Months          int
	}
	if json.NewDecoder(strings.NewReader(in)).Decode(&r) != nil {
		return "", errBad
	}
	start, err := time.Parse(isoDay, r.Start)
	if err != nil || r.Months < 1 || r.Months > 36 || !planAccepted(r.Amount.f, r.Months) {
		return "", errBad
	}
	a := pennies(r.Amount.val())
	charge := zero
	if r.Months > 6 {
		charge = pennies(mul(a, q("0.025")))
	}
	total := add(a, charge)
	var b strings.Builder
	fmt.Fprintf(&b, "HARBOUR SUPPLIES        Payment plan\n%s\n\n%-20s%12s\n", r.Customer, "AMOUNT", show(a))
	if charge.Sign() != 0 {
		fmt.Fprintf(&b, "%-20s%12s\n", "CHARGE", show(charge))
	}
	fmt.Fprintf(&b, "%-20s%12s\n\n", "TOTAL", show(total))
	each := cutPennies(quo(total, whole(r.Months)))
	left := total
	for i := 1; i <= r.Months; i++ {
		part := each
		if i == r.Months {
			part = left
		}
		left = sub(left, part)
		fmt.Fprintf(&b, "%2d  %-16s%12s %12s\n", i, start.AddDate(0, i-1, 0).Format("2 Jan 2006"), show(part), show(left))
	}
	return b.String(), nil
}

// planAccepted repeats the original's test in its own arithmetic: what it refuses stays
// refused. No amount is ever taken from here.
func planAccepted(a float64, months int) bool {
	hair := 0.000001
	if !(a > 0.01-hair) || a > 1e7 {
		return false
	}
	charge := 0.0
	if months > 6 {
		charge = float64(a * 0.025)
	}
	return float64(a+charge)/float64(months) > 10-hair
}
