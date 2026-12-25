// Package yearend sums up a year for the owners and the bank.
package yearend

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"harbour/ledger"
	"harbour/money"
)

// customers is how many of the best customers are listed.
const customers = 5

// reserve is what we set aside for goods that will come back: percent of the sales
// of the last quarter.
const reserve = 1.5

type sums struct{ sales, tax, purchases money.Amount }

func (s *sums) add(o sums) {
	s.sales += o.sales
	s.tax += o.tax
	s.purchases += o.purchases
}

// brackets writes a minus the way bookkeepers do, and keeps the digits in line.
func brackets(a money.Amount) string {
	if a < 0 && !a.Zero() {
		return "(" + (-a).String() + ")"
	}
	return a.String() + " "
}

// more compares sums that may differ by nothing but dust.
func more(a, b money.Amount) bool { return a > b && !(a - b).Zero() }

// year is what Print needs to know.
type year struct {
	months     [12]sums
	byCustomer map[string]money.Amount
	invoices   int
	invoiced   money.Amount
}

// collect adds up the rows of a year. Tax is what we owe after purchases.
func collect(rows []ledger.Row, number int) year {
	y := year{byCustomer: map[string]money.Amount{}}
	for _, r := range rows {
		if r.Day.Year() != number {
			continue
		}
		m := &y.months[r.Day.Month()-1]
		if r.Kind() == "P" {
			m.purchases += r.Net
			m.tax -= r.Tax
			continue
		}
		m.sales += r.Net
		m.tax += r.Tax
		if r.Account != "" {
			y.byCustomer[r.Account] += r.Net
		}
		if r.Kind() == "I" {
			y.invoices++
			y.invoiced += r.Net
		}
	}
	return y
}

// Print writes the summary of a year.
func Print(rows []ledger.Row, number int) string {
	y := collect(rows, number)
	var b strings.Builder
	fmt.Fprintf(&b, "YEAR %d\n\n%-12s%15s%15s%15s\n", number, "", "SALES ", "TAX ", "PURCHASES ")
	row := func(label string, s sums) {
		fmt.Fprintf(&b, "%-12s%15s%15s%15s\n", label, brackets(s.sales), brackets(s.tax), brackets(s.purchases))
	}
	var quarter, last, all sums
	best := 0
	for i, m := range y.months {
		row(time.Month(i+1).String(), m)
		quarter.add(m)
		if more(m.sales, y.months[best].sales) {
			best = i
		}
		if i%3 == 2 {
			row(fmt.Sprintf("  Quarter %d", i/3+1), quarter)
			all.add(quarter)
			last, quarter = quarter, sums{}
		}
	}
	row("TOTAL", all)

	b.WriteString("\n")
	line := func(label, value string) { fmt.Fprintf(&b, "%-27s%15s\n", label, value) }
	line("Sales less purchases", brackets(all.sales-all.purchases))
	if y.invoices > 0 {
		average := y.invoiced.Share(1, float64(y.invoices))
		line(fmt.Sprintf("Average of %d invoices", y.invoices), brackets(average))
	}
	line("Reserve for returns", brackets(last.sales.Times(reserve/100)))
	line("Best month", time.Month(best+1).String()+" ")

	b.WriteString("\nBEST CUSTOMERS\n")
	for i, name := range y.best() {
		fmt.Fprintf(&b, "%d  %-24.24s%15s\n", i+1, name, brackets(y.byCustomer[name]))
	}
	return b.String()
}

// best names the best customers, and those with the same sales by name.
func (y year) best() []string {
	var names []string
	for name := range y.byCustomer {
		names = append(names, name)
	}
	sort.Strings(names)
	sort.SliceStable(names, func(i, j int) bool {
		return more(y.byCustomer[names[i]], y.byCustomer[names[j]])
	})
	if len(names) > customers {
		names = names[:customers]
	}
	return names
}
